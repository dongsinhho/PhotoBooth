package cloudservice

import (
	"crypto/ed25519"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

type identityAPI struct {
	db                *sql.DB
	setupToken        string
	provisioningToken string
	limiter           *processLimiter
}
type accountPrincipal struct{ ID, TenantID, Email, Role string }
type stationPrincipal struct{ ID, TenantID, StoreID string }

type setupRequest struct {
	SetupToken string `json:"setup_token"`
	Email      string `json:"email"`
	Password   string `json:"password"`
	TenantName string `json:"tenant_name"`
	StoreName  string `json:"store_name"`
}
type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}
type storeRequest struct {
	Name string `json:"name"`
}
type enrollmentRequest struct {
	DisplayName string `json:"display_name"`
	PublicKey   string `json:"public_key"`
}
type pairRequest struct {
	StoreID     string `json:"store_id"`
	PairingCode string `json:"pairing_code"`
}
type pollRequest struct {
	PollSecret string `json:"poll_secret"`
}
type challengeRequest struct {
	StationID string `json:"station_id"`
}
type verifyRequest struct {
	StationID string `json:"station_id"`
	Nonce     string `json:"nonce"`
	Signature string `json:"signature"`
}

func (a *identityAPI) routes(mux *http.ServeMux) {
	mux.HandleFunc("POST /v1/setup", a.setup)
	mux.HandleFunc("POST /v1/tenants", a.provisionTenant)
	mux.HandleFunc("POST /v1/auth/login", a.login)
	mux.HandleFunc("POST /v1/auth/logout", a.logout)
	mux.HandleFunc("GET /v1/auth/me", a.me)
	mux.HandleFunc("POST /v1/stores", a.createStore)
	mux.HandleFunc("GET /v1/stores", a.listStores)
	mux.HandleFunc("POST /v1/stations/enrollments", a.startEnrollment)
	mux.HandleFunc("POST /v1/stations/enrollments/{id}/poll", a.pollEnrollment)
	mux.HandleFunc("POST /v1/stations/enrollments/{id}/pair", a.completeEnrollment)
	mux.HandleFunc("POST /v1/stations/auth/challenge", a.stationChallenge)
	mux.HandleFunc("POST /v1/stations/auth/verify", a.stationVerify)
	mux.HandleFunc("GET /v1/stations/me", a.stationMe)
	mux.HandleFunc("GET /v1/stores/{id}/stations", a.listStations)
	mux.HandleFunc("POST /v1/stations/{id}/revoke", a.revokeStation)
}

func (a *identityAPI) setup(w http.ResponseWriter, r *http.Request) {
	if a.setupToken == "" {
		writeJSON(w, http.StatusNotFound, errorBody("setup_disabled"))
		return
	}
	if !a.limiter.allow("setup:"+clientIP(r), 3, time.Hour) {
		writeJSON(w, http.StatusTooManyRequests, errorBody("rate_limited"))
		return
	}
	var in setupRequest
	if !decodeJSON(w, r, &in) {
		return
	}
	if !subtleCompare([]byte(in.SetupToken), []byte(a.setupToken)) || !validEmail(in.Email) || !validName(in.TenantName) || !validName(in.StoreName) {
		writeJSON(w, http.StatusBadRequest, errorBody("invalid_setup_request"))
		return
	}
	passwordHash, err := hashPassword(in.Password)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, errorBody("invalid_password"))
		return
	}
	tenantID, err := randomID()
	if err != nil {
		internalError(w)
		return
	}
	storeID, err := randomID()
	if err != nil {
		internalError(w)
		return
	}
	accountID, err := randomID()
	if err != nil {
		internalError(w)
		return
	}
	token, err := randomToken()
	if err != nil {
		internalError(w)
		return
	}
	ctx := r.Context()
	tx, err := a.db.BeginTx(ctx, nil)
	if err != nil {
		internalError(w)
		return
	}
	defer tx.Rollback()
	var consumed bool
	err = tx.QueryRowContext(ctx, `SELECT consumed FROM cloud_bootstrap WHERE singleton = TRUE FOR UPDATE`).Scan(&consumed)
	if errors.Is(err, sql.ErrNoRows) {
		_, err = tx.ExecContext(ctx, `INSERT INTO cloud_bootstrap(singleton,consumed) VALUES(TRUE,FALSE)`)
		if err == nil {
			consumed = false
		}
	}
	if err != nil {
		internalError(w)
		return
	}
	if consumed {
		writeJSON(w, http.StatusConflict, errorBody("setup_already_completed"))
		return
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO tenants(id,display_name) VALUES($1,$2)`, tenantID, strings.TrimSpace(in.TenantName))
	if err == nil {
		_, err = tx.ExecContext(ctx, `INSERT INTO stores(id,tenant_id,display_name) VALUES($1,$2,$3)`, storeID, tenantID, strings.TrimSpace(in.StoreName))
	}
	if err == nil {
		_, err = tx.ExecContext(ctx, `INSERT INTO accounts(id,tenant_id,email,password_hash,role) VALUES($1,$2,LOWER($3),$4,'owner')`, accountID, tenantID, strings.TrimSpace(in.Email), passwordHash)
	}
	if err == nil {
		_, err = tx.ExecContext(ctx, `INSERT INTO account_sessions(token_hash,account_id,tenant_id,expires_at) VALUES($1,$2,$3,$4)`, digest(token), accountID, tenantID, time.Now().Add(accountSessionTTL))
	}
	if err == nil {
		_, err = tx.ExecContext(ctx, `UPDATE cloud_bootstrap SET consumed=TRUE,consumed_at=NOW() WHERE singleton=TRUE`)
	}
	if err != nil {
		writeJSON(w, http.StatusConflict, errorBody("setup_conflict"))
		return
	}
	if err = tx.Commit(); err != nil {
		internalError(w)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"access_token": token, "token_type": "Bearer", "expires_in": int(accountSessionTTL.Seconds()), "tenant_id": tenantID, "store_id": storeID, "account_id": accountID})
}

type provisionTenantRequest struct {
	TenantName    string `json:"tenant_name"`
	StoreName     string `json:"store_name"`
	OwnerEmail    string `json:"owner_email"`
	OwnerPassword string `json:"owner_password"`
}

// provisionTenant is a private platform-operator API, not public self-registration.
func (a *identityAPI) provisionTenant(w http.ResponseWriter, r *http.Request) {
	if a.provisioningToken == "" {
		writeJSON(w, http.StatusNotFound, errorBody("provisioning_disabled"))
		return
	}
	if !a.limiter.allow("provision:"+clientIP(r), 10, time.Hour) {
		writeJSON(w, http.StatusTooManyRequests, errorBody("rate_limited"))
		return
	}
	supplied := r.Header.Get("X-PhotoBooth-Provisioning-Token")
	if !subtleCompare([]byte(supplied), []byte(a.provisioningToken)) {
		writeJSON(w, http.StatusUnauthorized, errorBody("unauthorized"))
		return
	}
	var in provisionTenantRequest
	if !decodeJSON(w, r, &in) {
		return
	}
	if !validName(in.TenantName) || !validName(in.StoreName) || !validEmail(in.OwnerEmail) {
		writeJSON(w, http.StatusBadRequest, errorBody("invalid_tenant_request"))
		return
	}
	passwordHash, err := hashPassword(in.OwnerPassword)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, errorBody("invalid_password"))
		return
	}
	tenantID, err := randomID()
	if err != nil {
		internalError(w)
		return
	}
	storeID, err := randomID()
	if err != nil {
		internalError(w)
		return
	}
	accountID, err := randomID()
	if err != nil {
		internalError(w)
		return
	}
	token, err := randomToken()
	if err != nil {
		internalError(w)
		return
	}
	tx, err := a.db.BeginTx(r.Context(), nil)
	if err != nil {
		internalError(w)
		return
	}
	defer tx.Rollback()
	_, err = tx.ExecContext(r.Context(), `INSERT INTO tenants(id,display_name) VALUES($1,$2)`, tenantID, strings.TrimSpace(in.TenantName))
	if err == nil {
		_, err = tx.ExecContext(r.Context(), `INSERT INTO stores(id,tenant_id,display_name) VALUES($1,$2,$3)`, storeID, tenantID, strings.TrimSpace(in.StoreName))
	}
	if err == nil {
		_, err = tx.ExecContext(r.Context(), `INSERT INTO accounts(id,tenant_id,email,password_hash,role) VALUES($1,$2,LOWER($3),$4,'owner')`, accountID, tenantID, strings.TrimSpace(in.OwnerEmail), passwordHash)
	}
	if err == nil {
		_, err = tx.ExecContext(r.Context(), `INSERT INTO account_sessions(token_hash,account_id,tenant_id,expires_at) VALUES($1,$2,$3,$4)`, digest(token), accountID, tenantID, time.Now().Add(accountSessionTTL))
	}
	if err != nil {
		writeJSON(w, http.StatusConflict, errorBody("tenant_provisioning_conflict"))
		return
	}
	if err = tx.Commit(); err != nil {
		internalError(w)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"access_token": token, "token_type": "Bearer", "expires_in": int(accountSessionTTL.Seconds()), "tenant_id": tenantID, "store_id": storeID, "account_id": accountID})
}

func (a *identityAPI) login(w http.ResponseWriter, r *http.Request) {
	if !a.limiter.allow("login:"+clientIP(r), 10, 15*time.Minute) {
		writeJSON(w, http.StatusTooManyRequests, errorBody("rate_limited"))
		return
	}
	var in loginRequest
	if !decodeJSON(w, r, &in) {
		return
	}
	var p accountPrincipal
	var passwordHash []byte
	err := a.db.QueryRowContext(r.Context(), `SELECT id,tenant_id,email,role,password_hash FROM accounts WHERE LOWER(email)=LOWER($1)`, strings.TrimSpace(in.Email)).Scan(&p.ID, &p.TenantID, &p.Email, &p.Role, &passwordHash)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		writeJSON(w, http.StatusServiceUnavailable, errorBody("service_unavailable"))
		return
	}
	if err != nil || !verifyPassword(in.Password, passwordHash) {
		writeJSON(w, http.StatusUnauthorized, errorBody("invalid_credentials"))
		return
	}
	token, err := randomToken()
	if err != nil {
		internalError(w)
		return
	}
	_, err = a.db.ExecContext(r.Context(), `INSERT INTO account_sessions(token_hash,account_id,tenant_id,expires_at) VALUES($1,$2,$3,$4)`, digest(token), p.ID, p.TenantID, time.Now().Add(accountSessionTTL))
	if err != nil {
		internalError(w)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"access_token": token, "token_type": "Bearer", "expires_in": int(accountSessionTTL.Seconds()), "tenant_id": p.TenantID, "account_id": p.ID, "email": p.Email, "role": p.Role})
}
func (a *identityAPI) account(r *http.Request) (accountPrincipal, error) {
	token := bearer(r)
	if token == "" {
		return accountPrincipal{}, sql.ErrNoRows
	}
	var p accountPrincipal
	err := a.db.QueryRowContext(r.Context(), `SELECT a.id,a.tenant_id,a.email,a.role FROM account_sessions s JOIN accounts a ON a.id=s.account_id AND a.tenant_id=s.tenant_id WHERE s.token_hash=$1 AND s.expires_at>NOW()`, digest(token)).Scan(&p.ID, &p.TenantID, &p.Email, &p.Role)
	return p, err
}
func (a *identityAPI) requireAccount(w http.ResponseWriter, r *http.Request) (accountPrincipal, bool) {
	p, err := a.account(r)
	if err != nil {
		writeJSON(w, http.StatusUnauthorized, errorBody("unauthorized"))
		return p, false
	}
	return p, true
}
func (a *identityAPI) logout(w http.ResponseWriter, r *http.Request) {
	if bearer(r) == "" {
		writeJSON(w, http.StatusUnauthorized, errorBody("unauthorized"))
		return
	}
	_, err := a.db.ExecContext(r.Context(), `DELETE FROM account_sessions WHERE token_hash=$1`, digest(bearer(r)))
	if err != nil {
		internalError(w)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "logged_out"})
}
func (a *identityAPI) me(w http.ResponseWriter, r *http.Request) {
	p, ok := a.requireAccount(w, r)
	if !ok {
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"account_id": p.ID, "tenant_id": p.TenantID, "email": p.Email, "role": p.Role})
}
func (a *identityAPI) createStore(w http.ResponseWriter, r *http.Request) {
	p, ok := a.requireAccount(w, r)
	if !ok {
		return
	}
	var in storeRequest
	if !decodeJSON(w, r, &in) {
		return
	}
	if !validName(in.Name) {
		writeJSON(w, http.StatusBadRequest, errorBody("invalid_store_name"))
		return
	}
	id, err := randomID()
	if err != nil {
		internalError(w)
		return
	}
	_, err = a.db.ExecContext(r.Context(), `INSERT INTO stores(id,tenant_id,display_name) VALUES($1,$2,$3)`, id, p.TenantID, strings.TrimSpace(in.Name))
	if err != nil {
		internalError(w)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"store_id": id, "name": strings.TrimSpace(in.Name)})
}
func (a *identityAPI) listStores(w http.ResponseWriter, r *http.Request) {
	p, ok := a.requireAccount(w, r)
	if !ok {
		return
	}
	rows, err := a.db.QueryContext(r.Context(), `SELECT id,display_name,created_at FROM stores WHERE tenant_id=$1 ORDER BY created_at,id`, p.TenantID)
	if err != nil {
		internalError(w)
		return
	}
	defer rows.Close()
	type item struct {
		ID        string    `json:"store_id"`
		Name      string    `json:"name"`
		CreatedAt time.Time `json:"created_at"`
	}
	out := []item{}
	for rows.Next() {
		var x item
		if err = rows.Scan(&x.ID, &x.Name, &x.CreatedAt); err != nil {
			internalError(w)
			return
		}
		out = append(out, x)
	}
	if rows.Err() != nil {
		internalError(w)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"stores": out})
}

func (a *identityAPI) startEnrollment(w http.ResponseWriter, r *http.Request) {
	if !a.limiter.allow("enroll:"+clientIP(r), 5, 15*time.Minute) {
		writeJSON(w, http.StatusTooManyRequests, errorBody("rate_limited"))
		return
	}
	var in enrollmentRequest
	if !decodeJSON(w, r, &in) {
		return
	}
	if !validName(in.DisplayName) {
		writeJSON(w, http.StatusBadRequest, errorBody("invalid_station_name"))
		return
	}
	pub, err := parsePublicKey(in.PublicKey)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, errorBody("invalid_public_key"))
		return
	}
	id, err := randomID()
	if err != nil {
		internalError(w)
		return
	}
	codeBytes, err := randomBytes(4)
	if err != nil {
		internalError(w)
		return
	}
	code := fmt.Sprintf("%08d", (uint32(codeBytes[0])<<24|uint32(codeBytes[1])<<16|uint32(codeBytes[2])<<8|uint32(codeBytes[3]))%100000000)
	poll, err := randomToken()
	if err != nil {
		internalError(w)
		return
	}
	_, err = a.db.ExecContext(r.Context(), `INSERT INTO station_enrollments(id,pairing_code_hash,poll_secret_hash,display_name,public_key,expires_at) VALUES($1,$2,$3,$4,$5,$6)`, id, digest(code), digest(poll), strings.TrimSpace(in.DisplayName), []byte(pub), time.Now().Add(enrollmentTTL))
	if err != nil {
		internalError(w)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"enrollment_id": id, "pairing_code": code, "poll_secret": poll, "expires_in": int(enrollmentTTL.Seconds())})
}
func (a *identityAPI) pollEnrollment(w http.ResponseWriter, r *http.Request) {
	if !a.limiter.allow("poll:"+clientIP(r), 30, 15*time.Minute) {
		writeJSON(w, http.StatusTooManyRequests, errorBody("rate_limited"))
		return
	}
	var in pollRequest
	if !decodeJSON(w, r, &in) {
		return
	}
	var status string
	var stationID sql.NullString
	var expires time.Time
	err := a.db.QueryRowContext(r.Context(), `SELECT status,station_id,expires_at FROM station_enrollments WHERE id=$1 AND poll_secret_hash=$2`, r.PathValue("id"), digest(in.PollSecret)).Scan(&status, &stationID, &expires)
	if err != nil {
		writeJSON(w, http.StatusNotFound, errorBody("enrollment_not_found"))
		return
	}
	if status == "pending" && time.Now().After(expires) {
		_, _ = a.db.ExecContext(r.Context(), `UPDATE station_enrollments SET status='expired' WHERE id=$1 AND status='pending'`, r.PathValue("id"))
		status = "expired"
	}
	if status != "paired" {
		writeJSON(w, http.StatusOK, map[string]string{"status": status})
		return
	}
	if time.Now().After(expires) {
		writeJSON(w, http.StatusGone, errorBody("poll_window_expired"))
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "paired", "station_id": stationID.String})
}
func (a *identityAPI) completeEnrollment(w http.ResponseWriter, r *http.Request) {
	p, ok := a.requireAccount(w, r)
	if !ok {
		return
	}
	if !a.limiter.allow("pair:"+p.ID, 20, 15*time.Minute) {
		writeJSON(w, http.StatusTooManyRequests, errorBody("rate_limited"))
		return
	}
	var in pairRequest
	if !decodeJSON(w, r, &in) {
		return
	}
	tx, err := a.db.BeginTx(r.Context(), nil)
	if err != nil {
		internalError(w)
		return
	}
	defer tx.Rollback()
	var name string
	var pub []byte
	var status string
	var expires time.Time
	err = tx.QueryRowContext(r.Context(), `SELECT display_name,public_key,status,expires_at FROM station_enrollments WHERE id=$1 AND pairing_code_hash=$2 FOR UPDATE`, r.PathValue("id"), digest(in.PairingCode)).Scan(&name, &pub, &status, &expires)
	if err != nil || status != "pending" || time.Now().After(expires) {
		writeJSON(w, http.StatusNotFound, errorBody("pairing_code_invalid_or_expired"))
		return
	}
	var storeExists bool
	err = tx.QueryRowContext(r.Context(), `SELECT EXISTS(SELECT 1 FROM stores WHERE id=$1 AND tenant_id=$2)`, in.StoreID, p.TenantID).Scan(&storeExists)
	if err != nil {
		internalError(w)
		return
	}
	if !storeExists {
		writeJSON(w, http.StatusNotFound, errorBody("store_not_found"))
		return
	}
	stationID, err := randomID()
	if err != nil {
		internalError(w)
		return
	}
	_, err = tx.ExecContext(r.Context(), `INSERT INTO stations(id,tenant_id,store_id,display_name,status,public_key) VALUES($1,$2,$3,$4,'active',$5)`, stationID, p.TenantID, in.StoreID, name, pub)
	if err == nil {
		_, err = tx.ExecContext(r.Context(), `UPDATE station_enrollments SET status='paired',tenant_id=$2,store_id=$3,station_id=$4,paired_at=NOW(),expires_at=NOW()+INTERVAL '24 hours',pairing_code_hash=$5 WHERE id=$1`, r.PathValue("id"), p.TenantID, in.StoreID, stationID, digest("consumed:"+r.PathValue("id")))
	}
	if err != nil {
		internalError(w)
		return
	}
	if err = tx.Commit(); err != nil {
		internalError(w)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "paired", "station_id": stationID})
}
func (a *identityAPI) stationChallenge(w http.ResponseWriter, r *http.Request) {
	if !a.limiter.allow("challenge:"+clientIP(r), 30, 15*time.Minute) {
		writeJSON(w, http.StatusTooManyRequests, errorBody("rate_limited"))
		return
	}
	var in challengeRequest
	if !decodeJSON(w, r, &in) {
		return
	}
	var active bool
	err := a.db.QueryRowContext(r.Context(), `SELECT EXISTS(SELECT 1 FROM stations WHERE id=$1 AND status='active')`, in.StationID).Scan(&active)
	if err != nil || !active {
		writeJSON(w, http.StatusUnauthorized, errorBody("station_not_active"))
		return
	}
	nonce, err := randomToken()
	if err != nil {
		internalError(w)
		return
	}
	_, err = a.db.ExecContext(r.Context(), `INSERT INTO station_challenges(nonce_hash,station_id,expires_at) VALUES($1,$2,$3)`, digest(nonce), in.StationID, time.Now().Add(challengeTTL))
	if err != nil {
		internalError(w)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"nonce": nonce, "expires_in": int(challengeTTL.Seconds())})
}
func (a *identityAPI) stationVerify(w http.ResponseWriter, r *http.Request) {
	if !a.limiter.allow("verify:"+clientIP(r), 30, 15*time.Minute) {
		writeJSON(w, http.StatusTooManyRequests, errorBody("rate_limited"))
		return
	}
	var in verifyRequest
	if !decodeJSON(w, r, &in) {
		return
	}
	sig, err := base64.RawStdEncoding.DecodeString(in.Signature)
	if err != nil || len(sig) != ed25519.SignatureSize {
		writeJSON(w, http.StatusUnauthorized, errorBody("invalid_station_proof"))
		return
	}
	tx, err := a.db.BeginTx(r.Context(), nil)
	if err != nil {
		internalError(w)
		return
	}
	defer tx.Rollback()
	var pub []byte
	var tenantID, storeID, status string
	var challengeExpires time.Time
	err = tx.QueryRowContext(r.Context(), `SELECT s.public_key,s.tenant_id,s.store_id,s.status,c.expires_at FROM station_challenges c JOIN stations s ON s.id=c.station_id WHERE c.nonce_hash=$1 AND c.station_id=$2 FOR UPDATE OF c`, digest(in.Nonce), in.StationID).Scan(&pub, &tenantID, &storeID, &status, &challengeExpires)
	if err != nil || status != "active" || time.Now().After(challengeExpires) || !ed25519.Verify(ed25519.PublicKey(pub), []byte(in.Nonce), sig) {
		writeJSON(w, http.StatusUnauthorized, errorBody("invalid_station_proof"))
		return
	}
	_, err = tx.ExecContext(r.Context(), `DELETE FROM station_challenges WHERE nonce_hash=$1`, digest(in.Nonce))
	if err != nil {
		internalError(w)
		return
	}
	token, err := randomToken()
	if err != nil {
		internalError(w)
		return
	}
	_, err = tx.ExecContext(r.Context(), `INSERT INTO station_sessions(token_hash,station_id,tenant_id,store_id,expires_at) VALUES($1,$2,$3,$4,$5)`, digest(token), in.StationID, tenantID, storeID, time.Now().Add(stationSessionTTL))
	if err != nil {
		internalError(w)
		return
	}
	if err = tx.Commit(); err != nil {
		internalError(w)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"access_token": token, "token_type": "Bearer", "expires_in": int(stationSessionTTL.Seconds()), "station_id": in.StationID, "tenant_id": tenantID, "store_id": storeID})
}
func (a *identityAPI) station(r *http.Request) (stationPrincipal, error) {
	token := bearer(r)
	if token == "" {
		return stationPrincipal{}, sql.ErrNoRows
	}
	var p stationPrincipal
	err := a.db.QueryRowContext(r.Context(), `SELECT ss.station_id,ss.tenant_id,ss.store_id FROM station_sessions ss JOIN stations s ON s.id=ss.station_id AND s.tenant_id=ss.tenant_id AND s.store_id=ss.store_id WHERE ss.token_hash=$1 AND ss.expires_at>NOW() AND s.status='active'`, digest(token)).Scan(&p.ID, &p.TenantID, &p.StoreID)
	return p, err
}
func (a *identityAPI) stationMe(w http.ResponseWriter, r *http.Request) {
	p, err := a.station(r)
	if err != nil {
		writeJSON(w, http.StatusUnauthorized, errorBody("unauthorized"))
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"station_id": p.ID, "tenant_id": p.TenantID, "store_id": p.StoreID})
}
func (a *identityAPI) listStations(w http.ResponseWriter, r *http.Request) {
	p, ok := a.requireAccount(w, r)
	if !ok {
		return
	}
	storeID := r.PathValue("id")
	var exists bool
	err := a.db.QueryRowContext(r.Context(), `SELECT EXISTS(SELECT 1 FROM stores WHERE id=$1 AND tenant_id=$2)`, storeID, p.TenantID).Scan(&exists)
	if err != nil || !exists {
		writeJSON(w, http.StatusNotFound, errorBody("store_not_found"))
		return
	}
	rows, err := a.db.QueryContext(r.Context(), `SELECT id,display_name,status,created_at,revoked_at FROM stations WHERE tenant_id=$1 AND store_id=$2 ORDER BY created_at,id`, p.TenantID, storeID)
	if err != nil {
		internalError(w)
		return
	}
	defer rows.Close()
	type item struct {
		ID        string       `json:"station_id"`
		Name      string       `json:"name"`
		Status    string       `json:"status"`
		Created   time.Time    `json:"created_at"`
		RevokedAt sql.NullTime `json:"revoked_at,omitempty"`
	}
	out := []item{}
	for rows.Next() {
		var x item
		if err = rows.Scan(&x.ID, &x.Name, &x.Status, &x.Created, &x.RevokedAt); err != nil {
			internalError(w)
			return
		}
		out = append(out, x)
	}
	if rows.Err() != nil {
		internalError(w)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"stations": out})
}
func (a *identityAPI) revokeStation(w http.ResponseWriter, r *http.Request) {
	p, ok := a.requireAccount(w, r)
	if !ok {
		return
	}
	result, err := a.db.ExecContext(r.Context(), `UPDATE stations SET status='revoked',revoked_at=NOW() WHERE id=$1 AND tenant_id=$2 AND status='active'`, r.PathValue("id"), p.TenantID)
	if err != nil {
		internalError(w)
		return
	}
	n, _ := result.RowsAffected()
	if n == 0 {
		writeJSON(w, http.StatusNotFound, errorBody("station_not_found"))
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "revoked"})
}

func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 16*1024)
	defer r.Body.Close()
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		writeJSON(w, http.StatusBadRequest, errorBody("invalid_request"))
		return false
	}
	if err := dec.Decode(&struct{}{}); err != io.EOF {
		writeJSON(w, http.StatusBadRequest, errorBody("invalid_request"))
		return false
	}
	return true
}
func errorBody(code string) map[string]string { return map[string]string{"error": code} }
func internalError(w http.ResponseWriter) {
	writeJSON(w, http.StatusInternalServerError, errorBody("internal_error"))
}

package googleoauth_test

// The oracle of the freeze test in api_freeze_test.go: the exported surface
// both packages promise, one rendered line per exported declaration.

// exportedSurfaceOracle is the frozen public surface: one rendered line per
// exported declaration, sorted, googletest lines prefixed "googletest/ ".
const exportedSurfaceOracle = `const FileParse
const FileRead
field FileError.Err
field FileError.Kind
field FileError.Path
field Grant.OnPersistFailure
field SignIn.AuthURL
field SignIn.CallbackURL
field SignIn.State
field SignInOptions.CallbackURL
field SignInOptions.LoginHint
field SignInOptions.Scopes
field SignInRecord.RedirectURI
field SignInRecord.State
field SignInRecord.Verifier
func Cause
func GrantRevoked
func IsLoopbackHost
func LoadClient
func LoadGrantFile
func MatchesSignIn
func NewFileStore
func ParseRedirect
func SaveGrantFile
func SignInRecordPath
googletest/ field Exchange.Code
googletest/ field Exchange.RedirectURI
googletest/ field Exchange.Verifier
googletest/ field IssuedAuth.Challenge
googletest/ field IssuedAuth.RedirectURI
googletest/ field IssuedAuth.State
googletest/ field Refresh.RefreshToken
googletest/ field TokenServer.HTTP
googletest/ func NewTokenServer
googletest/ func ParseAuthURL
googletest/ func RedirectURL
googletest/ func WriteCredentials
googletest/ method (*TokenServer) BindCode
googletest/ method (*TokenServer) Endpoint
googletest/ method (*TokenServer) Exchanges
googletest/ method (*TokenServer) FailWith
googletest/ method (*TokenServer) Issued
googletest/ method (*TokenServer) Refreshes
googletest/ method (*TokenServer) Revoke
googletest/ method (*TokenServer) WithholdRefreshToken
googletest/ method (*TokenServer) WriteCredentials
googletest/ type Exchange
googletest/ type IssuedAuth
googletest/ type Refresh
googletest/ type TokenServer
iface Store.ClearSignIn
iface Store.LoadGrant
iface Store.LoadSignIn
iface Store.SaveGrant
iface Store.SaveSignIn
method (*FileError) Error
method (*FileError) Unwrap
method (Client) BeginSignIn
method (Client) CallbackFor
method (Client) CompleteSignIn
method (Client) CompleteSignInWithCode
method (Client) LoadGrant
method (Client) RunLoopbackSignIn
method (Client) RunPasteSignIn
method (FileStore) ClearSignIn
method (FileStore) LoadGrant
method (FileStore) LoadSignIn
method (FileStore) SaveGrant
method (FileStore) SaveSignIn
method (Grant) HTTPClient
method (Grant) TokenSource
type Client
type FileError
type FileErrorKind
type FileStore
type Grant
type SignIn
type SignInOptions
type SignInRecord
type Store
var ErrClientRejected
var ErrConsentRefused
var ErrCredentialsLoad
var ErrExchange
var ErrGrantRevoked
var ErrLoopback
var ErrNoCredentials
var ErrNoGrant
var ErrNoRedirectURI
var ErrNoRefreshToken
var ErrNoScopes
var ErrNoSignIn
var ErrPaste
var ErrRedirectNoCode
var ErrRedirectNoState
var ErrStaleSignIn
var ErrStoreWrite
`

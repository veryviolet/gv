package auth

// DefaultClientID is the public OAuth client id of the gv application on
// gitverse.ru. It is not a secret. The application is a public client, so
// login does not send a client secret. Its redirect is exactly CallbackURL.
// --client-id and GV_OAUTH_CLIENT_ID override it.
const DefaultClientID = "cc09d550-49f8-42d8-b8a6-49241d74fc39"

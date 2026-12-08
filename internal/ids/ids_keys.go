package ids

// PublicKey is the node ID prefix of a user's SSH public key (card 068),
// [0, ID] like an account's. Believed: no capture has a key's node ID, and
// GitHub's "migrating global node IDs" doc doesn't list it.
const PublicKey Kind = "PK"

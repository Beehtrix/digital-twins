package ids

import "github.com/jay-aye-see-kay/digital-twins/internal/msgpack"

// IssueType's IDs carry the organisation's, as Team's do: [0,
// organisationID, typeID] (captured, issues-rest: "IT_kwDOFZhgG8441HcL" is
// type 953448203 of the test org, 362307611). IssueTypeNode makes one and
// ParseRepoNode reads it.
const IssueType Kind = "IT"

// IssueTypeNode is an issue type's node ID: "IT_" and the MessagePack array
// [0, organisationID, typeID].
func IssueTypeNode(orgID, typeID int64) string {
	return nodeIn(IssueType, msgpack.Array3, 0, orgID, typeID)
}

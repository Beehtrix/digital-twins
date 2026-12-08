package fidelity

// Card 074's topics.

// causeOutsideTopics is GitHub's topics being every repository's on GitHub,
// where the twin's are only those its world gave a repository.
const causeOutsideTopics = "GitHub's topics include those of repositories outside the test org"

func topicDeclarations() []Declared {
	const outside = "every persona's topic(name: \"github\") finds GitHub's topic, which repositories outside the test org have (no lab repository has a topic: get-all-topics is {\"names\": []} for each); the twin's topics are its world's, created by the first repository given one, so it answers null. Nothing to fix: GitHub's world beyond the test org (docs/graphql-organisation.md#topics)"
	return []Declared{
		{Cause: causeOutsideTopics, Reason: outside, Scenario: scOrgUsers, Steps: []int{1214, 1228, 1242, 1256}, Where: "body.data.topic", Kind: DivType},
	}
}

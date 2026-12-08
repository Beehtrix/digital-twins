package rest

import (
	"context"
	"errors"
	"fmt"
	"net/url"

	"github.com/jay-aye-see-kay/digital-twins/internal/github/auth"
	"github.com/jay-aye-see-kay/digital-twins/internal/github/rest/oas"
	"github.com/jay-aye-see-kay/digital-twins/internal/projection/prproj"
)

// labelObj is a label, as a repository's label list and an issue's or a pull
// request's labels send it (archived_at inside an issue or a pull request is
// an overlay field: overlay.txt).
func (x *exchange) labelObj(l prproj.Label) *obj {
	return newObj().set("id", l.ID).set("node_id", l.NodeID()).
		set("url", x.repoAPI(l.Repo)+"/labels/"+url.PathEscape(l.Name)).
		set("name", l.Name).set("description", optString(l.Description)).set("color", l.Color).
		set("default", l.Default).set("archived_at", labelArchivedAt(l)).set("archived_by", labelArchivedBy(l))
}

// IssuesListLabelsForRepo is GET /repos/{owner}/{repo}/labels: the
// repository's labels in creation order, which puts GitHub's ten defaults
// first in their names' order (captured; the order of labels made later is
// believed).
func (s *service) IssuesListLabelsForRepo(ctx context.Context, params oas.IssuesListLabelsForRepoParams) (oas.IssuesListLabelsForRepoRes, error) {
	x, v := exchangeFrom(ctx), auth.ViewerFrom(ctx)
	r, err := s.repo(ctx, x, v, params.Owner, params.Repo)
	if err != nil {
		return nil, err
	}
	pg, err := x.paginate(params.PerPage.Value, params.Page.Value)
	if err != nil {
		return nil, err
	}
	page, err := s.pulls.RepoLabels(ctx, v, r.FullName(), prproj.LabelsByCreated, false, pg.args())
	if err != nil {
		return nil, fmt.Errorf("labels: %w", err)
	}
	objs := make([]*obj, len(page.Items))
	for i, l := range page.Items {
		objs[i] = x.labelObj(l)
	}
	items, err := decodeAll[oas.Label](objs)
	if err != nil {
		return nil, err
	}
	path := fmt.Sprintf("/repositories/%d/labels", r.ID)
	return &oas.IssuesListLabelsForRepoOKHeaders{Link: optLink(x.link(path, pg, page.Total)), Response: items}, nil
}

// IssuesGetLabel is GET /repos/{owner}/{repo}/labels/{name}, by name ignoring
// case. A deleted label is a 404 (captured).
func (s *service) IssuesGetLabel(ctx context.Context, params oas.IssuesGetLabelParams) (oas.IssuesGetLabelRes, error) {
	x, v := exchangeFrom(ctx), auth.ViewerFrom(ctx)
	r, err := s.repo(ctx, x, v, params.Owner, params.Repo)
	if err != nil {
		return nil, err
	}
	l, err := s.pulls.RepoLabel(ctx, v, r.FullName(), params.Name)
	if errors.Is(err, prproj.ErrNotFound) {
		return nil, x.notFound()
	}
	if err != nil {
		return nil, fmt.Errorf("label: %w", err)
	}
	var out oas.Label
	if err := decodeInto(x.labelObj(l), &out); err != nil {
		return nil, err
	}
	return &out, nil
}

package paperreview

import (
	"context"

	"github.com/tamnd/any-cli/kit"
	"github.com/tamnd/any-cli/kit/errs"
)

// domain.go exposes PaperReview.ai as a kit Domain so a multi-domain host can
// blank-import it:
//
//	import _ "github.com/tamnd/paperreview-cli/paperreview"
//
// The same Domain also builds the standalone paperreview binary (cmd/paperreview).

const (
	// Host is the primary PaperReview domain.
	Host = "paperreview.ai"
)

func init() { kit.Register(Domain{}) }

// Domain is the PaperReview.ai driver.
type Domain struct{}

func (Domain) Info() kit.DomainInfo {
	return kit.DomainInfo{
		Scheme: "paperreview",
		Hosts:  []string{Host},
		Identity: kit.Identity{
			Binary: "paperreview",
			Short:  "Fetch and submit AI paper reviews from paperreview.ai.",
			Long: `Fetch and submit AI paper reviews from paperreview.ai.

paperreview talks to the public paperreview.ai REST API. No API key is
required. It returns clean JSON records that pipe into jq, sqlite-utils,
and your own scripts.`,
			Site: Host,
			Repo: "https://github.com/tamnd/paperreview-cli",
		},
	}
}

func (Domain) Register(app *kit.App) {
	app.SetClient(newKitClient)

	// review: fetch a paper review by token.
	kit.Handle(app, kit.OpMeta{
		Name:     "review",
		Group:    "read",
		Single:   true,
		Resolver: true,
		URIType:  "review",
		Summary:  "Fetch a paper review by token",
		Args:     []kit.Arg{{Name: "token", Help: "review token returned by submit"}},
	}, reviewHandler)

	// submit: submit a paper URL for AI review.
	kit.Handle(app, kit.OpMeta{
		Name:    "submit",
		Group:   "write",
		Single:  true,
		URIType: "submit",
		Summary: "Submit a paper URL for AI review",
		Args:    []kit.Arg{{Name: "url", Help: "URL of the paper to review"}},
	}, submitHandler)
}

// newKitClient builds the paperreview client from the kit host config.
func newKitClient(_ context.Context, cfg kit.Config) (any, error) {
	c := DefaultConfig()
	if cfg.UserAgent != "" {
		c.UserAgent = cfg.UserAgent
	}
	if cfg.Rate > 0 {
		c.Rate = cfg.Rate
	}
	if cfg.Retries > 0 {
		c.Retries = cfg.Retries
	}
	if cfg.Timeout > 0 {
		c.Timeout = cfg.Timeout
	}
	return NewClient(c), nil
}

// --- inputs ---

type reviewInput struct {
	Token  string  `kit:"arg"   help:"review token returned by submit"`
	Client *Client `kit:"inject"`
}

type submitInput struct {
	URL    string  `kit:"arg"   help:"URL of the paper to review"`
	Client *Client `kit:"inject"`
}

// --- handlers ---

func reviewHandler(ctx context.Context, in reviewInput, emit func(*ReviewResult) error) error {
	if in.Token == "" {
		return errs.Usage("token is required")
	}
	r, err := in.Client.Review(ctx, in.Token)
	if err != nil {
		return err
	}
	return emit(r)
}

func submitHandler(ctx context.Context, in submitInput, emit func(*SubmitResult) error) error {
	if in.URL == "" {
		return errs.Usage("url is required")
	}
	r, err := in.Client.Submit(ctx, in.URL)
	if err != nil {
		return err
	}
	return emit(r)
}

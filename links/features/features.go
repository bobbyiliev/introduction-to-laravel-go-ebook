package features

import (
	"context"

	"go.laravel.com/feature"
	"go.laravel.com/lottery"

	"app/models"
)

// VoteOnDetails shows a vote button on the link details page,
// for one user in two while we try it out.
var VoteOnDetails = feature.Define("vote_on_details", func(ctx context.Context, user *models.User) (bool, error) {
	return lottery.Odds(1, 2).Draw(ctx), nil
})

var All = []feature.Definition{VoteOnDetails}

package http

import "net/http"
import "github.com/go-netcore/abs/http/features"

type IHttpFeaturesBuilder[TCache any] interface {
	Build(f *features.FeatureReferences[TCache], w http.ResponseWriter, r *http.Request) (features.IFeatureCollection, error)
}

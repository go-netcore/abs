package features

type HttpRequestFeature struct {
	IHttpRequestFeature
}

func ExampleFetch() {
	type cache struct {
		req		IHttpRequestFeature
		res		IHttpResponseFeature
	}
	// instantiate object.
	var ref *FeatureReferences[cache] = &FeatureReferences[cache]{}
	ref.Ctor()

	// full generic parameter example
	r1 := Fetch[cache, IHttpRequestFeature, string](ref, &ref.Cache.req, "test", func(state string) IHttpRequestFeature {
		return &HttpRequestFeature{}
	})
	// if the factory delegate type is correct, the generic parameter can be omitted
	r2 := Fetch(ref, &ref.Cache.req, "test", func(state string) IHttpRequestFeature {
		return &HttpRequestFeature{}
	})
	r1.Method()
	r2.Method()
}

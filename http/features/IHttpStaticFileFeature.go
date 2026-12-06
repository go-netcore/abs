package features

type IHttpStaticFileFeature interface {
	ContentRootPath() string
	WebRootPath() string
}

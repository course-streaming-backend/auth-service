package transport

func (a *Api) registerRoutes() {
	registerHealthRoutes(a.api)
}

package main

func (a *App) ProfileGet(productID string) APIResult {
	ctx, cancel := a.requestContext()
	defer cancel()
	v, err := a.runtime.Wiki.GetProfile(ctx, productID)
	if err != nil {
		return a.apiFail("ProfileGet", err)
	}
	return apiOK(v)
}

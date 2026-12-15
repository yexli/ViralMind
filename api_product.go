package main

import (
	"encoding/base64"
	"strings"

	"viralmind/internal/domain"
	"viralmind/internal/product"
)

func (a *App) ProductList() APIResult {
	ctx, cancel := a.requestContext()
	defer cancel()
	list, err := a.runtime.Products.List(ctx)
	if err != nil {
		return a.apiFail("ProductList", err)
	}
	return apiOK(list)
}

func (a *App) ProductGet(id string) APIResult {
	ctx, cancel := a.requestContext()
	defer cancel()
	p, err := a.runtime.Products.Get(ctx, id)
	if err != nil {
		return a.apiFail("ProductGet", err)
	}
	return apiOK(p)
}

func (a *App) ProductSave(input domain.ProductInput) APIResult {
	ctx, cancel := a.requestContext()
	defer cancel()
	p, err := a.runtime.Products.Save(ctx, input)
	if err != nil {
		return a.apiFail("ProductSave", err)
	}
	return apiOK(p)
}

func (a *App) ProductDeleteImpact(id string) APIResult {
	ctx, cancel := a.requestContext()
	defer cancel()
	impact, err := a.runtime.Products.DeleteImpact(ctx, id)
	if err != nil {
		return a.apiFail("ProductDeleteImpact", err)
	}
	return apiOK(impact)
}

func (a *App) ProductDelete(id string, confirmed bool) APIResult {
	ctx, cancel := a.requestContext()
	defer cancel()
	if err := a.runtime.Products.Delete(ctx, id, confirmed); err != nil {
		return a.apiFail("ProductDelete", err)
	}
	return apiOK(nil)
}

// AssetImportImage accepts raw base64 or a data URL. The decoded bytes, never a
// filename, are validated by product.ValidateImage.
func (a *App) AssetImportImage(dataBase64 string) APIResult {
	ctx, cancel := a.requestContext()
	defer cancel()
	s := strings.TrimSpace(dataBase64)
	if i := strings.Index(s, ","); i >= 0 {
		s = s[i+1:]
	}
	if len(s) > base64.StdEncoding.EncodedLen(product.MaxImageBytes)+8 {
		return a.apiFail("AssetImportImage", domain.Err("INVALID_IMAGE", "图片不能超过 10 MB。"))
	}
	raw, err := base64.StdEncoding.DecodeString(s)
	if err != nil {
		return a.apiFail("AssetImportImage", domain.Err("INVALID_IMAGE", "图片数据无法解码。"))
	}
	aasset, err := a.runtime.Products.ImportImage(ctx, raw)
	if err != nil {
		return a.apiFail("AssetImportImage", err)
	}
	return apiOK(aasset)
}

func (a *App) AssetDataURL(assetID string) APIResult {
	ctx, cancel := a.requestContext()
	defer cancel()
	b, mime, err := a.runtime.Products.ReadAsset(ctx, assetID)
	if err != nil {
		return a.apiFail("AssetDataURL", err)
	}
	return apiOK("data:" + mime + ";base64," + base64.StdEncoding.EncodeToString(b))
}

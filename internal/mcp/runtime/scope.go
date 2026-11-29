// Copyright (c) 2026 Khramtsov Aleksei (seniorGolang@gmail.com).
// conditions defined in file 'LICENSE', which is part of this project source code.
package runtime

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
)

type connScopeKey struct{}

func WithConnScope(ctx context.Context, scope string) (scoped context.Context) {

	scoped = context.WithValue(ctx, connScopeKey{}, scope)
	return scoped
}

func connScopeFromCtx(ctx context.Context) (scope string) {

	scope, _ = ctx.Value(connScopeKey{}).(string)
	return scope
}

func registryKey(scope string, id json.RawMessage) (key string) {

	key = scope + "\x00" + string(id)
	return key
}

func subjectHash(token string) (hash string) {

	sum := sha256.Sum256([]byte(token))
	hash = hex.EncodeToString(sum[:8])
	return hash
}

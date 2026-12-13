package invalidtag

import "github.com/tsoniclang/gotots/internal/target/tsgo"

func invalidTag(factory tsgo.Factory, access tsgo.PropertyAccessExpression) {
	factory.JsxClosingElement(access)
}

package mapper

var TagMap = map[string]string{
	"group": "div",
	"text":  "p",
	"rect":  "div",
}

func GetTag(nodeType string) string {

	tag, ok := TagMap[nodeType]

	if !ok {
		return "div"
	}

	return tag
}

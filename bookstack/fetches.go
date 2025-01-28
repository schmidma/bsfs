package bookstack

func GetBooks(api *Api) ([]Entity, error) {
	return GetListRecursive(api, "books")
}

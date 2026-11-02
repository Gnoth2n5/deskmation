package itemlists

import "deskmation/internal/model"

// Properties định nghĩa tham số cho node Item Lists
var Properties = []model.PropertyDefinition{
	{
		Name:        "operation",
		DisplayName: "Operation",
		Type:        "options",
		Default:     "splitOutItems",
		Description: "Thao tác xử lý danh sách phần tử",
		Required:    true,
		Options: []model.PropertyOption{
			{Name: "Split Out Items (Array -> Items)", Value: "splitOutItems"},
			{Name: "Concatenate Items (Items -> Single Array)", Value: "concatenateItems"},
			{Name: "Sort Items", Value: "sort"},
			{Name: "Limit Items", Value: "limit"},
			{Name: "Remove Duplicates", Value: "removeDuplicates"},
		},
	},
	{
		Name:        "fieldToSplitOut",
		DisplayName: "Field to Split Out",
		Type:        "string",
		Default:     "items",
		Placeholder: "items hoặc data.orders",
		Description: "Tên trường chứa mảng cần tách thành từng Item riêng biệt",
		DisplayOptions: &model.DisplayOptions{
			Show: map[string][]interface{}{
				"operation": {"splitOutItems"},
			},
		},
	},
	{
		Name:        "destinationField",
		DisplayName: "Destination Field",
		Type:        "string",
		Default:     "data",
		Placeholder: "data hoặc allItems",
		Description: "Tên trường chứa mảng gộp của tất cả các Items",
		DisplayOptions: &model.DisplayOptions{
			Show: map[string][]interface{}{
				"operation": {"concatenateItems"},
			},
		},
	},
	{
		Name:        "sortField",
		DisplayName: "Sort Field",
		Type:        "string",
		Default:     "id",
		Placeholder: "id hoặc createdAt hoặc name",
		Description: "Trường dữ liệu dùng để sắp xếp",
		DisplayOptions: &model.DisplayOptions{
			Show: map[string][]interface{}{
				"operation": {"sort"},
			},
		},
	},
	{
		Name:        "sortOrder",
		DisplayName: "Sort Order",
		Type:        "options",
		Default:     "asc",
		Description: "Thứ tự sắp xếp: Tăng dần (Ascending) hoặc Giảm dần (Descending)",
		Options: []model.PropertyOption{
			{Name: "Ascending (A-Z, 0-9)", Value: "asc"},
			{Name: "Descending (Z-A, 9-0)", Value: "desc"},
		},
		DisplayOptions: &model.DisplayOptions{
			Show: map[string][]interface{}{
				"operation": {"sort"},
			},
		},
	},
	{
		Name:        "sortType",
		DisplayName: "Sort Type",
		Type:        "options",
		Default:     "auto",
		Description: "Kiểu dữ liệu so sánh",
		Options: []model.PropertyOption{
			{Name: "Auto Detect", Value: "auto"},
			{Name: "Number", Value: "number"},
			{Name: "String", Value: "string"},
		},
		DisplayOptions: &model.DisplayOptions{
			Show: map[string][]interface{}{
				"operation": {"sort"},
			},
		},
	},
	{
		Name:        "maxItems",
		DisplayName: "Max Items",
		Type:        "number",
		Default:     10,
		Description: "Số lượng phần tử tối đa cần giữ lại",
		DisplayOptions: &model.DisplayOptions{
			Show: map[string][]interface{}{
				"operation": {"limit"},
			},
		},
	},
	{
		Name:        "keep",
		DisplayName: "Keep",
		Type:        "options",
		Default:     "first",
		Description: "Lấy N phần tử đầu tiên hay cuối cùng",
		Options: []model.PropertyOption{
			{Name: "First Items", Value: "first"},
			{Name: "Last Items", Value: "last"},
		},
		DisplayOptions: &model.DisplayOptions{
			Show: map[string][]interface{}{
				"operation": {"limit"},
			},
		},
	},
	{
		Name:        "compareField",
		DisplayName: "Compare Field",
		Type:        "string",
		Default:     "",
		Placeholder: "id hoặc email (để trống để so sánh toàn bộ đối tượng)",
		Description: "Trường dùng làm khóa khử trùng lặp",
		DisplayOptions: &model.DisplayOptions{
			Show: map[string][]interface{}{
				"operation": {"removeDuplicates"},
			},
		},
	},
}


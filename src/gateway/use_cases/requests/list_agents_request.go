package requests

type ListAgentSortBy string
type ListAgentSortByList []ListAgentSortBy

const (
	ListAgentSortByName              ListAgentSortBy = "name"
	ListAgentSortByOwner             ListAgentSortBy = "owner"
	ListAgentSortByCreatedAt         ListAgentSortBy = "createdAt"
	ListAgentSortByCollectionAddress ListAgentSortBy = "collectionAddress"
)

func GetAllListAgentSortBy() ListAgentSortByList {
	return ListAgentSortByList{
		ListAgentSortByName,
		ListAgentSortByOwner,
		ListAgentSortByCreatedAt,
		ListAgentSortByCollectionAddress,
	}
}

// String is the registry's own sortBy value: it maps that to a column itself.
func (s ListAgentSortBy) String() string {
	return string(s)
}

func (l ListAgentSortByList) Contains(sortBy ListAgentSortBy) bool {
	for _, s := range l {
		if s == sortBy {
			return true
		}
	}
	return false
}

type ListAgentsRequest struct {
	PaginateRequest
	SortBy   *ListAgentSortBy `query:"sortBy"`
	IsMinted *bool            `query:"isMinted"`
}

func (r *ListAgentsRequest) Sanitize() {
	r.PaginateRequest.Sanitize()

	if r.SortDirection == nil || !GetAllSortDirection().Contains(*r.SortDirection) {
		defaultSortDirection := SortDirectionAsc
		r.SortDirection = &defaultSortDirection
	}

	if r.SortBy == nil {
		defaultSortBy := ListAgentSortByCreatedAt
		r.SortBy = &defaultSortBy
	}

	if !GetAllListAgentSortBy().Contains(*r.SortBy) {
		defaultSortBy := ListAgentSortByCreatedAt
		r.SortBy = &defaultSortBy
	}
}

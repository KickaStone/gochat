package request

type GetContactInfoRequest struct {
	ContactID string `json:"contact_id"`
}

type BlackContactRequest struct {
	OwnerID   string `json:"owner_id"`
	ContactID string `json:"contact_id"`
}

type DeleteContactRequest struct {
	OwnerID   string `json:"owner_id"`
	ContactID string `json:"contact_id"`
}

type ApplyContactRequest struct {
	OwnerID     string `json:"owner_id"`
	ContactType int8   `json:"contact_type"`
	ContactID   string `json:"contact_id"`
	Message     string `json:"message"`
}

type MyContactRequest struct {
	OwnerID string `json:"owner_id"`
}

type PassOrRejectContactApplyRequest struct {
	ApplyID string `json:"apply_id"`
}

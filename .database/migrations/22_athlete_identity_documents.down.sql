ALTER TABLE root.athletes
	DROP CONSTRAINT IF EXISTS athletes_identity_unit_code_kind_check,
	DROP CONSTRAINT IF EXISTS athletes_identity_required_when_kind_set_check,
	DROP CONSTRAINT IF EXISTS athletes_identity_empty_when_no_kind_check,
	DROP CONSTRAINT IF EXISTS athletes_identity_document_kind_check;

ALTER TABLE root.athletes
	DROP COLUMN IF EXISTS identity_unit_code,
	DROP COLUMN IF EXISTS identity_issued_by,
	DROP COLUMN IF EXISTS identity_issued_on,
	DROP COLUMN IF EXISTS identity_number,
	DROP COLUMN IF EXISTS identity_series,
	DROP COLUMN IF EXISTS identity_document_kind;
ALTER TABLE root.athletes
	ADD COLUMN identity_document_kind TEXT NULL,
	ADD COLUMN identity_series VARCHAR(20) NULL,
	ADD COLUMN identity_number VARCHAR(20) NULL,
	ADD COLUMN identity_issued_on DATE NULL,
	ADD COLUMN identity_issued_by VARCHAR(500) NULL,
	ADD COLUMN identity_unit_code VARCHAR(7) NULL;

ALTER TABLE root.athletes
	ADD CONSTRAINT athletes_identity_document_kind_check CHECK (
		identity_document_kind IS NULL
		OR identity_document_kind IN ('passport', 'birth_certificate')
	),
	ADD CONSTRAINT athletes_identity_empty_when_no_kind_check CHECK (
		identity_document_kind IS NOT NULL
		OR (
			identity_series IS NULL
			AND identity_number IS NULL
			AND identity_issued_on IS NULL
			AND identity_issued_by IS NULL
			AND identity_unit_code IS NULL
		)
	),
	ADD CONSTRAINT athletes_identity_required_when_kind_set_check CHECK (
		identity_document_kind IS NULL
		OR (
			identity_series IS NOT NULL AND btrim(identity_series) <> ''
			AND identity_number IS NOT NULL AND btrim(identity_number) <> ''
			AND identity_issued_on IS NOT NULL
			AND identity_issued_by IS NOT NULL AND btrim(identity_issued_by) <> ''
		)
	),
	ADD CONSTRAINT athletes_identity_unit_code_kind_check CHECK (
		(
			identity_document_kind = 'passport'
			AND identity_unit_code IS NOT NULL
			AND identity_unit_code ~ '^\d{3}-\d{3}$'
		)
		OR (
			identity_document_kind = 'birth_certificate'
			AND identity_unit_code IS NULL
		)
		OR identity_document_kind IS NULL
	);
-- DROP SCHEMA policy_issue;

CREATE SCHEMA policy_issue AUTHORIZATION imsproduct_admin_user;

-- DROP TYPE policy_issue."age_proof_type_enum";

CREATE TYPE policy_issue."age_proof_type_enum" AS ENUM (
	'AADHAAR',
	'BIRTH_CERTIFICATE',
	'SCHOOL_CERTIFICATE',
	'PASSPORT',
	'VOTER_ID',
	'DRIVING_LICENSE',
	'PAN',
	'OTHER_STANDARD',
	'NON_STANDARD_AFFIDAVIT',
	'NON_STANDARD_DECLARATION');

-- DROP TYPE policy_issue."approver_decision_enum";

CREATE TYPE policy_issue."approver_decision_enum" AS ENUM (
	'APPROVED',
	'REJECTED',
	'RETURNED',
	'MISSING_DOCUMENTS');

-- DROP TYPE policy_issue."bulk_upload_status_enum";

CREATE TYPE policy_issue."bulk_upload_status_enum" AS ENUM (
	'PROCESSING',
	'COMPLETED',
	'FAILED');

-- DROP TYPE policy_issue."change_type_enum";

CREATE TYPE policy_issue."change_type_enum" AS ENUM (
	'INSERT',
	'UPDATE',
	'DELETE');

-- DROP TYPE policy_issue."channel_enum";

CREATE TYPE policy_issue."channel_enum" AS ENUM (
	'DIRECT',
	'AGENCY',
	'WEB',
	'MOBILE',
	'POS',
	'CSC');

-- DROP TYPE policy_issue."deformity_type_enum";

CREATE TYPE policy_issue."deformity_type_enum" AS ENUM (
	'CONGENITAL',
	'NON_CONGENITAL',
	'BOTH');

-- DROP TYPE policy_issue."document_type_enum";

CREATE TYPE policy_issue."document_type_enum" AS ENUM (
	'PROPOSAL_FORM',
	'DOB_PROOF',
	'ADDRESS_PROOF',
	'PHOTO_ID',
	'MEDICAL_REPORT',
	'PAYMENT_COPY',
	'HEALTH_DECLARATION',
	'PHOTO',
	'INCOME_PROOF',
	'EMPLOYMENT_PROOF',
	'OTHER');

-- DROP TYPE policy_issue."entry_path_enum";

CREATE TYPE policy_issue."entry_path_enum" AS ENUM (
	'WITHOUT_AADHAAR',
	'WITH_AADHAAR',
	'BULK_UPLOAD',
	'QUOTE_CONVERSION');

-- DROP TYPE policy_issue."flc_start_date_rule_enum";

CREATE TYPE policy_issue."flc_start_date_rule_enum" AS ENUM (
	'DISPATCH_DATE',
	'DELIVERY_DATE',
	'EMAIL_SENT_DATE');

-- DROP TYPE policy_issue."flc_status_enum";

CREATE TYPE policy_issue."flc_status_enum" AS ENUM (
	'NOT_STARTED',
	'ACTIVE',
	'EXPIRED',
	'CANCELLED');

-- DROP TYPE policy_issue."gender_enum";

CREATE TYPE policy_issue."gender_enum" AS ENUM (
	'MALE',
	'FEMALE',
	'OTHER',
	'ALL');

-- DROP TYPE policy_issue.gtrgm;

CREATE TYPE policy_issue.gtrgm (
	INPUT = policy_issue.gtrgm_in,
	OUTPUT = policy_issue.gtrgm_out,
	ALIGNMENT = 4,
	STORAGE = plain,
	CATEGORY = U,
	DELIMITER = ',');

-- DROP TYPE policy_issue."habit_frequency_enum";

CREATE TYPE policy_issue."habit_frequency_enum" AS ENUM (
	'NO',
	'FREQUENTLY',
	'OCCASIONALLY');

-- DROP TYPE policy_issue."mandate_status_enum";

CREATE TYPE policy_issue."mandate_status_enum" AS ENUM (
	'PENDING',
	'ACTIVE',
	'SUSPENDED',
	'CANCELLED');

-- DROP TYPE policy_issue."mandate_type_enum";

CREATE TYPE policy_issue."mandate_type_enum" AS ENUM (
	'ECS',
	'NACH',
	'SI',
	'POSB_AUTO_DEBIT');

-- DROP TYPE policy_issue."marital_status_enum";

CREATE TYPE policy_issue."marital_status_enum" AS ENUM (
	'SINGLE',
	'MARRIED',
	'DIVORCED',
	'WIDOWED');

-- DROP TYPE policy_issue."medical_status_enum";

CREATE TYPE policy_issue."medical_status_enum" AS ENUM (
	'NOT_REQUIRED',
	'PENDING',
	'APPROVED',
	'REJECTED',
	'EXPIRED');

-- DROP TYPE policy_issue."missing_document_stage_enum";

CREATE TYPE policy_issue."missing_document_stage_enum" AS ENUM (
	'QC_REVIEW',
	'APPROVAL');

-- DROP TYPE policy_issue."missing_document_status_enum";

CREATE TYPE policy_issue."missing_document_status_enum" AS ENUM (
	'PENDING',
	'UPLOADED',
	'WAIVED');

-- DROP TYPE policy_issue."payment_method_enum";

CREATE TYPE policy_issue."payment_method_enum" AS ENUM (
	'CASH',
	'CHEQUE',
	'DD',
	'ONLINE',
	'POSB',
	'NACH');

-- DROP TYPE policy_issue."policy_category_enum";

CREATE TYPE policy_issue."policy_category_enum" AS ENUM (
	'Endowment',
	'MoneyBack',
	'Joint',
	'Child',
	'Whole_life',
	'Convertible');

-- DROP TYPE policy_issue."policy_taken_under_enum";

CREATE TYPE policy_issue."policy_taken_under_enum" AS ENUM (
	'HUF',
	'MWPA',
	'OTHER');

-- DROP TYPE policy_issue."premium_frequency_enum";

CREATE TYPE policy_issue."premium_frequency_enum" AS ENUM (
	'MONTHLY',
	'QUARTERLY',
	'HALF_YEARLY',
	'YEARLY');

-- DROP TYPE policy_issue."premium_payer_type_enum";

CREATE TYPE policy_issue."premium_payer_type_enum" AS ENUM (
	'SELF',
	'EMPLOYER',
	'DDO',
	'THIRD_PARTY');

-- DROP TYPE policy_issue."product_category_enum";

CREATE TYPE policy_issue."product_category_enum" AS ENUM (
	'WLA',
	'CWLA',
	'EA',
	'AEA',
	'JLA',
	'CHILD',
	'TEN_YEAR');

-- DROP TYPE policy_issue."product_type_enum";

CREATE TYPE policy_issue."product_type_enum" AS ENUM (
	'PLI',
	'RPLI');

-- DROP TYPE policy_issue."proposal_status_enum";

CREATE TYPE policy_issue."proposal_status_enum" AS ENUM (
	'DRAFT',
	'INDEXED',
	'DATA_ENTRY',
	'QC_PENDING',
	'QC_APPROVED',
	'QC_REJECTED',
	'QC_RETURNED',
	'PENDING_MEDICAL',
	'MEDICAL_APPROVED',
	'MEDICAL_REJECTED',
	'APPROVAL_PENDING',
	'APPROVED',
	'REJECTED',
	'ISSUED',
	'DISPATCHED',
	'FREE_LOOK_ACTIVE',
	'ACTIVE',
	'FLC_CANCELLED',
	'CANCELLED_DEATH',
	'APPROVAL_RETURNED',
	'QC_MISSING_DOCUMENTS',
	'APPROVAL_MISSING_DOCUMENTS');

-- DROP TYPE policy_issue."proposer_relationship_enum";

CREATE TYPE policy_issue."proposer_relationship_enum" AS ENUM (
	'PARENT',
	'SPOUSE',
	'EMPLOYER',
	'HUF_KARTA',
	'GUARDIAN',
	'OTHER',
	'SELF');

-- DROP TYPE policy_issue."qr_decision_enum";

CREATE TYPE policy_issue."qr_decision_enum" AS ENUM (
	'APPROVED',
	'REJECTED',
	'RETURNED',
	'MISSING_DOCUMENTS');

-- DROP TYPE policy_issue."quote_status_enum";

CREATE TYPE policy_issue."quote_status_enum" AS ENUM (
	'GENERATED',
	'CONVERTED',
	'EXPIRED');

-- DROP TYPE policy_issue."relationship_enum";

CREATE TYPE policy_issue."relationship_enum" AS ENUM (
	'FATHER',
	'MOTHER',
	'SPOUSE',
	'SON',
	'DAUGHTER',
	'BROTHER',
	'SISTER',
	'GRANDFATHER',
	'GRANDMOTHER',
	'UNCLE',
	'AUNT',
	'NEPHEW',
	'NIECE',
	'FRIEND',
	'OTHER');

-- DROP TYPE policy_issue."rider_status_enum";

CREATE TYPE policy_issue."rider_status_enum" AS ENUM (
	'ACTIVE',
	'LAPSED',
	'CANCELLED');

-- DROP TYPE policy_issue."salutation_enum";

CREATE TYPE policy_issue."salutation_enum" AS ENUM (
	'MR',
	'MRS',
	'MS',
	'DR',
	'SHRI',
	'SMT',
	'KUM');

-- DROP TYPE policy_issue."subsequent_payment_mode_enum";

CREATE TYPE policy_issue."subsequent_payment_mode_enum" AS ENUM (
	'CASH',
	'ONLINE',
	'NACH',
	'STANDING_INSTRUCTION',
	'POSB');

-- DROP TYPE policy_issue."trust_type_enum";

CREATE TYPE policy_issue."trust_type_enum" AS ENUM (
	'INDIVIDUAL',
	'CORPORATE');

-- DROP SEQUENCE policy_issue.policy_issue_seq;

CREATE SEQUENCE policy_issue.policy_issue_seq
	INCREMENT BY 1
	MINVALUE 1
	MAXVALUE 9223372036854775807
	START 1
	CACHE 1
	NO CYCLE;
-- DROP SEQUENCE policy_issue.proposal_agent_proposal_agent_id_seq;

CREATE SEQUENCE policy_issue.proposal_agent_proposal_agent_id_seq
	INCREMENT BY 1
	MINVALUE 1
	MAXVALUE 9223372036854775807
	START 1
	CACHE 1
	NO CYCLE;
-- DROP SEQUENCE policy_issue.proposal_first_premium_details_first_prem_id_seq;

CREATE SEQUENCE policy_issue.proposal_first_premium_details_first_prem_id_seq
	INCREMENT BY 1
	MINVALUE 1
	MAXVALUE 9223372036854775807
	START 1
	CACHE 1
	NO CYCLE;
-- DROP SEQUENCE policy_issue.proposal_insured_insured_id1_seq;

CREATE SEQUENCE policy_issue.proposal_insured_insured_id1_seq
	INCREMENT BY 1
	MINVALUE 1
	MAXVALUE 9223372036854775807
	START 1
	CACHE 1
	NO CYCLE;
-- DROP SEQUENCE policy_issue.proposer_additional_info_additional_info_id_seq;

CREATE SEQUENCE policy_issue.proposer_additional_info_additional_info_id_seq
	INCREMENT BY 1
	MINVALUE 1
	MAXVALUE 9223372036854775807
	START 1
	CACHE 1
	NO CYCLE;
-- DROP SEQUENCE policy_issue.rebate_master_reabate_id_seq;

CREATE SEQUENCE policy_issue.rebate_master_reabate_id_seq
	INCREMENT BY 1
	MINVALUE 1
	MAXVALUE 2147483647
	START 1
	CACHE 1
	NO CYCLE;
-- DROP SEQUENCE policy_issue.spouse_details_spouse_detail_id_seq;

CREATE SEQUENCE policy_issue.spouse_details_spouse_detail_id_seq
	INCREMENT BY 1
	MINVALUE 1
	MAXVALUE 9223372036854775807
	START 1
	CACHE 1
	NO CYCLE;
-- DROP SEQUENCE policy_issue.workflow_rules_rule_id_seq;

CREATE SEQUENCE policy_issue.workflow_rules_rule_id_seq
	INCREMENT BY 1
	MINVALUE 1
	MAXVALUE 9223372036854775807
	START 1
	CACHE 1
	NO CYCLE;
-- DROP SEQUENCE policy_issue.ys_average_age_avg_age_seq_id_seq;

CREATE SEQUENCE policy_issue.ys_average_age_avg_age_seq_id_seq
	INCREMENT BY 1
	MINVALUE 1
	MAXVALUE 2147483647
	START 1
	CACHE 1
	NO CYCLE;-- policy_issue.aadhaar_sessions definition

-- Drop table

-- DROP TABLE policy_issue.aadhaar_sessions;

CREATE TABLE policy_issue.aadhaar_sessions (
	session_id varchar(100) NOT NULL,
	transaction_id varchar(100) NOT NULL,
	aadhaar_number varchar(12) NOT NULL,
	user_data jsonb NULL,
	otp_verified bool DEFAULT false NULL,
	created_at timestamptz DEFAULT now() NOT NULL,
	expires_at timestamptz NOT NULL,
	CONSTRAINT aadhaar_sessions_pkey PRIMARY KEY (session_id),
	CONSTRAINT aadhaar_sessions_transaction_id_key UNIQUE (transaction_id)
);
COMMENT ON TABLE policy_issue.aadhaar_sessions IS 'E-006b: Temporary Aadhaar session storage for authentication flow';


-- policy_issue.approval_routing_config definition

-- Drop table

-- DROP TABLE policy_issue.approval_routing_config;

CREATE TABLE policy_issue.approval_routing_config (
	config_id int8 DEFAULT nextval('policy_issue.policy_issue_seq'::regclass) NOT NULL,
	sa_min numeric(15, 2) NOT NULL,
	sa_max numeric(15, 2) NOT NULL,
	approver_level int4 NOT NULL,
	approver_role varchar(50) NOT NULL,
	is_active bool DEFAULT true NOT NULL,
	created_at timestamptz DEFAULT now() NOT NULL,
	updated_at timestamptz DEFAULT now() NOT NULL,
	CONSTRAINT approval_routing_config_approver_level_check CHECK (((approver_level >= 1) AND (approver_level <= 3))),
	CONSTRAINT approval_routing_config_pkey PRIMARY KEY (config_id),
	CONSTRAINT chk_sa_range CHECK ((sa_max >= sa_min))
);
COMMENT ON TABLE policy_issue.approval_routing_config IS 'E-005: Approval routing by SA. BR-POL-016';


-- policy_issue.bulk_upload_batch definition

-- Drop table

-- DROP TABLE policy_issue.bulk_upload_batch;

CREATE TABLE policy_issue.bulk_upload_batch (
	batch_id int8 DEFAULT nextval('policy_issue.policy_issue_seq'::regclass) NOT NULL,
	file_name varchar(200) NOT NULL,
	total_rows int4 NOT NULL,
	success_count int4 DEFAULT 0 NOT NULL,
	failure_count int4 DEFAULT 0 NOT NULL,
	error_report_doc_id varchar(50) NULL,
	status policy_issue."bulk_upload_status_enum" DEFAULT 'PROCESSING'::policy_issue.bulk_upload_status_enum NOT NULL,
	uploaded_by int8 NOT NULL,
	uploaded_at timestamptz DEFAULT now() NOT NULL,
	completed_at timestamptz NULL,
	metadata jsonb NULL,
	CONSTRAINT bulk_upload_batch_pkey PRIMARY KEY (batch_id),
	CONSTRAINT chk_row_counts CHECK (((success_count + failure_count) <= total_rows))
);


-- policy_issue.free_look_config definition

-- Drop table

-- DROP TABLE policy_issue.free_look_config;

CREATE TABLE policy_issue.free_look_config (
	config_id int8 DEFAULT nextval('policy_issue.policy_issue_seq'::regclass) NOT NULL,
	channel policy_issue."channel_enum" NOT NULL,
	product_type policy_issue."product_type_enum" NULL,
	period_days int4 DEFAULT 15 NOT NULL,
	start_date_rule policy_issue."flc_start_date_rule_enum" DEFAULT 'DISPATCH_DATE'::policy_issue.flc_start_date_rule_enum NOT NULL,
	is_active bool DEFAULT true NOT NULL,
	created_at timestamptz DEFAULT now() NOT NULL,
	updated_at timestamptz DEFAULT now() NOT NULL,
	CONSTRAINT chk_flc_period_positive CHECK ((period_days > 0)),
	CONSTRAINT free_look_config_pkey PRIMARY KEY (config_id)
);


-- policy_issue.policy_number_sequence definition

-- Drop table

-- DROP TABLE policy_issue.policy_number_sequence;

CREATE TABLE policy_issue.policy_number_sequence (
	sequence_id int8 DEFAULT nextval('policy_issue.policy_issue_seq'::regclass) NOT NULL,
	product_type policy_issue."product_type_enum" NOT NULL,
	series_prefix varchar(10) NOT NULL,
	next_value int8 DEFAULT 1 NOT NULL,
	format_pattern varchar(50) DEFAULT '{prefix}-{year}-{value:06d}'::character varying NOT NULL,
	CONSTRAINT policy_number_sequence_pkey PRIMARY KEY (sequence_id),
	CONSTRAINT uq_product_series UNIQUE (product_type, series_prefix)
);


-- policy_issue.premium_rate_master definition

-- Drop table

-- DROP TABLE policy_issue.premium_rate_master;

CREATE TABLE policy_issue.premium_rate_master (
	rate_id int8 DEFAULT nextval('policy_issue.policy_issue_seq'::regclass) NOT NULL,
	product_code varchar(20) NOT NULL,
	product_type policy_issue."product_type_enum" NOT NULL,
	product_category policy_issue."product_category_enum" NOT NULL,
	age_at_entry int4 NOT NULL,
	premium_ceasing_age int4 NULL,
	term int4 NULL,
	gender policy_issue."gender_enum" NOT NULL,
	periodicity policy_issue."premium_frequency_enum" NOT NULL,
	sum_assd varchar NULL,
	premium_per_sumassd numeric(10, 4) NOT NULL,
	effective_from date DEFAULT now() NOT NULL,
	effective_to date NULL,
	is_active bool DEFAULT true NOT NULL,
	created_at timestamptz DEFAULT now() NOT NULL,
	updated_at timestamptz DEFAULT now() NOT NULL,
	version_id varchar(10) NULL,
	created_by int8 NULL,
	updated_by int8 NULL,
	CONSTRAINT chk_age_positive CHECK ((age_at_entry >= 0)),
	CONSTRAINT chk_rate_positive CHECK ((premium_per_sumassd > (0)::numeric)),
	CONSTRAINT chk_term_or_ceasing_age CHECK ((((product_category = ANY (ARRAY['AEA'::policy_issue.product_category_enum, 'JLA'::policy_issue.product_category_enum])) AND (term IS NOT NULL)) OR ((product_category = ANY (ARRAY['EA'::policy_issue.product_category_enum, 'CHILD'::policy_issue.product_category_enum, 'WLA'::policy_issue.product_category_enum, 'CWLA'::policy_issue.product_category_enum])) AND (premium_ceasing_age IS NOT NULL)))),
	CONSTRAINT chk_term_positive CHECK ((term > 0)),
	CONSTRAINT premium_rate_master_pkey PRIMARY KEY (rate_id),
	CONSTRAINT premium_rate_master_product_code_age_gender_term_from_key UNIQUE (product_code, age_at_entry, gender, term)
);


-- policy_issue.product_catalog definition

-- Drop table

-- DROP TABLE policy_issue.product_catalog;

CREATE TABLE policy_issue.product_catalog (
	product_code varchar(20) NOT NULL,
	product_name varchar(100) NOT NULL,
	product_type policy_issue."product_type_enum" NOT NULL,
	product_category policy_issue."product_category_enum" DEFAULT 'EA'::policy_issue.product_category_enum NOT NULL,
	min_sum_assured numeric(15, 2) NOT NULL,
	max_sum_assured numeric(15, 2) NULL,
	min_entry_age int4 NOT NULL,
	max_entry_age int4 NOT NULL,
	max_maturity_age int4 NULL,
	min_term int4 NOT NULL,
	premium_ceasing_age_options jsonb NULL,
	available_frequencies jsonb NOT NULL,
	medical_sa_threshold numeric(15, 2) NULL,
	is_sa_decrease_allowed bool DEFAULT true NOT NULL,
	is_active bool DEFAULT true NOT NULL,
	effective_from date DEFAULT now() NOT NULL,
	effective_to date NULL,
	description text NULL,
	created_at timestamptz DEFAULT now() NOT NULL,
	updated_at timestamptz DEFAULT now() NOT NULL,
	deleted_at timestamptz NULL,
	plan_code varchar(20) NULL,
	status varchar(20) NULL,
	close_date varchar(50) NULL,
	created_by varchar(50) NULL,
	updated_by varchar(50) NULL,
	product_code_old int4 NULL,
	edit_allowed bool NULL,
	CONSTRAINT chk_entry_age_range CHECK (((min_entry_age >= 0) AND (max_entry_age >= min_entry_age))),
	CONSTRAINT chk_min_max_sa CHECK (((min_sum_assured > (0)::numeric) AND ((max_sum_assured IS NULL) OR (max_sum_assured >= min_sum_assured)))),
	CONSTRAINT chk_term_positive CHECK ((min_term > 0)),
	CONSTRAINT product_catalog_pkey PRIMARY KEY (product_code)
);
CREATE INDEX idx_product_catalog_active ON policy_issue.product_catalog USING btree (is_active) WHERE ((is_active = true) AND (deleted_at IS NULL));
CREATE INDEX idx_product_catalog_type ON policy_issue.product_catalog USING btree (product_type) WHERE (deleted_at IS NULL);
COMMENT ON TABLE policy_issue.product_catalog IS 'E-001: Product catalog for PLI/RPLI products. BR-POL-011, BR-POL-012';


-- policy_issue.proposer_additional_info definition

-- Drop table

-- DROP TABLE policy_issue.proposer_additional_info;

CREATE TABLE policy_issue.proposer_additional_info (
	additional_info_id bigserial NOT NULL,
	proposal_id int8 NOT NULL,
	num_children int4 NULL,
	is_pregnant_now bool NULL,
	date_last_delivery date NULL,
	expected_month_of_delivery varchar(7) NULL,
	miscarriage_details text NULL,
	policy_taken_under policy_issue."policy_taken_under_enum" NOT NULL,
	huf_details jsonb NULL,
	mwpa_details jsonb NULL,
	created_at timestamp DEFAULT now() NULL,
	created_by int8 NULL,
	updated_by int8 NULL,
	approved_by int8 NULL,
	upadated_at timestamp DEFAULT now() NULL,
	approved_at timestamp DEFAULT now() NULL,
	deleted_at timestamp DEFAULT now() NULL,
	CONSTRAINT proposer_additional_info_num_children_check CHECK ((num_children >= 0)),
	CONSTRAINT proposer_additional_info_pkey PRIMARY KEY (additional_info_id),
	CONSTRAINT unique_proposal_additional_info UNIQUE (proposal_id)
);


-- policy_issue.rebate_master definition

-- Drop table

-- DROP TABLE policy_issue.rebate_master;

CREATE TABLE policy_issue.rebate_master (
	rebate_id int4 DEFAULT nextval('policy_issue.rebate_master_reabate_id_seq'::regclass) NOT NULL,
	product_code varchar(32) NULL,
	min_sum_assd numeric(10, 2) NULL,
	multiples_of_sum_assd numeric(10, 2) NULL,
	rebate_amount numeric(10, 2) NULL,
	status varchar(30) NULL,
	remakrs varchar(500) NULL,
	created_by int8 NULL,
	created_at timestamp DEFAULT now() NOT NULL,
	updated_by int8 NULL,
	updated_at timestamp DEFAULT now() NOT NULL,
	CONSTRAINT rebate_master_pk PRIMARY KEY (rebate_id)
);


-- policy_issue.spouse_details definition

-- Drop table

-- DROP TABLE policy_issue.spouse_details;

CREATE TABLE policy_issue.spouse_details (
	spouse_detail_id bigserial NOT NULL,
	proposal_id int8 NOT NULL,
	spouse_customer_id int8 NOT NULL,
	spouse_name varchar(10) NOT NULL,
	spouse_date_of_birth date NULL,
	spouse_age_proof policy_issue."age_proof_type_enum" NULL,
	spouse_age_proof_id varchar(20) NULL,
	spouse_age_proof_document_id varchar(50) NULL,
	nationality varchar(20) NULL,
	created_at timestamp DEFAULT now() NULL,
	created_by int8 NULL,
	updated_by int8 NULL,
	approved_by int8 NULL,
	upadated_at timestamp DEFAULT now() NULL,
	approved_at timestamp DEFAULT now() NULL,
	deleted_at timestamp DEFAULT now() NULL,
	CONSTRAINT spouse_details_info_pkey PRIMARY KEY (spouse_detail_id),
	CONSTRAINT spouse_details_ukey UNIQUE (proposal_id)
);


-- policy_issue.workflow_rules definition

-- Drop table

-- DROP TABLE policy_issue.workflow_rules;

CREATE TABLE policy_issue.workflow_rules (
	rule_id bigserial NOT NULL,
	ekyc_required bool NULL,
	sa_max numeric(15, 2) NULL,
	medical_status bool NULL,
	skip_data_entry bool NULL,
	skip_qc bool NULL,
	skip_approver bool NULL,
	active_flag bool DEFAULT true NULL,
	CONSTRAINT workflow_rules_pkey PRIMARY KEY (rule_id)
);


-- policy_issue.ys_average_age definition

-- Drop table

-- DROP TABLE policy_issue.ys_average_age;

CREATE TABLE policy_issue.ys_average_age (
	avg_age_seq_id serial4 NOT NULL,
	age_difference int2 NULL,
	age_addition_to_lower_age int2 NULL,
	status varchar NULL,
	created_by varchar(30) NULL,
	created_date timestamp DEFAULT now() NULL,
	updated_by varchar(30) NULL,
	updated_date timestamp DEFAULT now() NULL,
	CONSTRAINT ys_average_age_pk PRIMARY KEY (avg_age_seq_id)
);


-- policy_issue.premium_rates definition

-- Drop table

-- DROP TABLE policy_issue.premium_rates;

CREATE TABLE policy_issue.premium_rates (
	rate_id int8 DEFAULT nextval('policy_issue.policy_issue_seq'::regclass) NOT NULL,
	product_code varchar(20) NOT NULL,
	product_type varchar(20) NULL,
	age_at_entry int4 NOT NULL,
	term int4 NOT NULL,
	gender policy_issue."gender_enum" NOT NULL,
	periodicity varchar(20) NULL,
	sum_assd varchar NULL,
	premium_per_sumassd numeric(10, 4) NOT NULL,
	effective_from date DEFAULT now() NOT NULL,
	effective_to date NULL,
	is_active bool DEFAULT true NOT NULL,
	created_at timestamptz DEFAULT now() NOT NULL,
	updated_at timestamptz DEFAULT now() NOT NULL,
	version_id varchar(10) NULL,
	created_by int8 NULL,
	updated_by int8 NULL,
	CONSTRAINT chk_age_positive CHECK ((age_at_entry >= 0)),
	CONSTRAINT chk_rate_positive CHECK ((premium_per_sumassd > (0)::numeric)),
	CONSTRAINT chk_term_positive CHECK ((term > 0)),
	CONSTRAINT premium_rates_pkey PRIMARY KEY (rate_id),
	CONSTRAINT premium_rates_product_code_age_gender_term_effective_from_key UNIQUE (product_code, age_at_entry, gender, term, effective_from),
	CONSTRAINT premium_rates_product_code_fkey FOREIGN KEY (product_code) REFERENCES policy_issue.product_catalog(product_code)
);


-- policy_issue.proposals definition

-- Drop table

-- DROP TABLE policy_issue.proposals;

CREATE TABLE policy_issue.proposals (
	proposal_id int8 DEFAULT nextval('policy_issue.policy_issue_seq'::regclass) NOT NULL,
	proposal_number varchar(30) NOT NULL,
	quote_ref_number varchar(30) NULL,
	customer_id int8 NULL, -- MANDATORY: Primary insured customer ID from Customer Service
	spouse_customer_id int8 NULL,
	proposer_customer_id int8 NULL,
	is_proposer_same_as_insured bool DEFAULT true NOT NULL,
	premium_payer_type policy_issue."premium_payer_type_enum" DEFAULT 'SELF'::policy_issue.premium_payer_type_enum NULL,
	payer_customer_id int8 NULL,
	product_code varchar(20) NOT NULL,
	policy_type policy_issue."product_type_enum" NOT NULL,
	sum_assured numeric(15, 2) NOT NULL,
	policy_term int4 NOT NULL,
	premium_ceasing_age_term int4 NULL,
	premium_payment_frequency policy_issue."premium_frequency_enum" NOT NULL,
	base_premium numeric(12, 2) NULL,
	gst_amount numeric(10, 2) NULL,
	total_premium numeric(12, 2) NULL,
	annual_premium_equivalent numeric(12, 2) NULL,
	modal_premium numeric(12, 2) NULL,
	additional_premium numeric(12, 2) NULL,
	status policy_issue."proposal_status_enum" DEFAULT 'DRAFT'::policy_issue.proposal_status_enum NOT NULL,
	current_stage varchar(20) DEFAULT 'INDEXING'::character varying NOT NULL, -- Current processing stage: INDEXING, DATA_ENTRY, QC_REVIEW, APPROVAL, MEDICAL, ISSUANCE
	entry_path policy_issue."entry_path_enum" NOT NULL,
	channel policy_issue."channel_enum" NOT NULL,
	workflow_id varchar(100) NULL,
	created_by int8 NOT NULL,
	created_at timestamp DEFAULT now() NOT NULL,
	updated_at timestamp DEFAULT now() NOT NULL,
	updated_by int8 NULL,
	deleted_at timestamptz NULL,
	version_id int4 DEFAULT 1 NOT NULL,
	metadata jsonb NULL,
	search_vector tsvector NULL,
	insurant_name varchar(100) NULL,
	policy_number varchar(30) NULL,
	acceptance_date date NULL,
	policy_plan varchar(100) NULL,
	agent_id int8 NULL,
	agent_code varchar(30) NULL,
	cumulative_sum_assured numeric(15, 2) NULL,
	CONSTRAINT chk_proposal_coverage_present CHECK (((policy_term > 0) OR (premium_ceasing_age_term > 0))),
	CONSTRAINT chk_proposal_sa_positive CHECK ((sum_assured > (0)::numeric)),
	CONSTRAINT chk_proposer_required CHECK ((((is_proposer_same_as_insured = true) AND (proposer_customer_id IS NULL)) OR ((is_proposer_same_as_insured = false) AND (proposer_customer_id IS NOT NULL)))),
	CONSTRAINT proposals_pkey PRIMARY KEY (proposal_id),
	CONSTRAINT proposals_proposal_number_key UNIQUE (proposal_number),
	CONSTRAINT proposals_product_code_fkey FOREIGN KEY (product_code) REFERENCES policy_issue.product_catalog(product_code)
);
CREATE INDEX idx_proposal_created_at ON policy_issue.proposals USING btree (created_at) WHERE (deleted_at IS NULL);
CREATE INDEX idx_proposal_current_stage ON policy_issue.proposals USING btree (current_stage) WHERE (deleted_at IS NULL);
CREATE INDEX idx_proposal_customer ON policy_issue.proposals USING btree (customer_id) WHERE (deleted_at IS NULL);
CREATE INDEX idx_proposal_number ON policy_issue.proposals USING btree (proposal_number);
CREATE INDEX idx_proposal_product ON policy_issue.proposals USING btree (product_code) WHERE (deleted_at IS NULL);
CREATE INDEX idx_proposal_proposer ON policy_issue.proposals USING btree (proposer_customer_id) WHERE ((proposer_customer_id IS NOT NULL) AND (deleted_at IS NULL));
CREATE INDEX idx_proposal_spouse ON policy_issue.proposals USING btree (spouse_customer_id) WHERE ((spouse_customer_id IS NOT NULL) AND (deleted_at IS NULL));
CREATE INDEX idx_proposal_stage_status ON policy_issue.proposals USING btree (current_stage, status) WHERE (deleted_at IS NULL);
CREATE INDEX idx_proposal_status ON policy_issue.proposals USING btree (status) WHERE (deleted_at IS NULL);
CREATE INDEX idx_proposal_status_created ON policy_issue.proposals USING btree (status, created_at DESC) WHERE (deleted_at IS NULL);
COMMENT ON TABLE policy_issue.proposals IS 'E-007: Core proposal record (minimal). Phase data in separate tables to reduce burden';

-- Column comments

COMMENT ON COLUMN policy_issue.proposals.customer_id IS 'MANDATORY: Primary insured customer ID from Customer Service';
COMMENT ON COLUMN policy_issue.proposals.current_stage IS 'Current processing stage: INDEXING, DATA_ENTRY, QC_REVIEW, APPROVAL, MEDICAL, ISSUANCE';

-- Table Triggers

create trigger trg_proposals_updated_at before
update
    on
    policy_issue.proposals for each row execute function policy_issue.update_updated_at_column();
create trigger trg_proposal_workflow_transition before
update
    on
    policy_issue.proposals for each row execute function policy_issue.validate_workflow_transition();
create trigger trg_proposal_current_stage before
insert
    or
update
    on
    policy_issue.proposals for each row execute function policy_issue.update_current_stage();


-- policy_issue."quote" definition

-- Drop table

-- DROP TABLE policy_issue."quote";

CREATE TABLE policy_issue."quote" (
	quote_id int8 DEFAULT nextval('policy_issue.policy_issue_seq'::regclass) NOT NULL,
	quote_ref_number varchar(30) NOT NULL,
	product_code varchar(20) NOT NULL,
	policy_type policy_issue."product_type_enum" NOT NULL,
	customer_id int8 NULL, -- Customer ID if quote is linked to existing customer
	proposer_name varchar(200) NULL,
	proposer_dob date NULL,
	proposer_gender policy_issue."gender_enum" NULL,
	proposer_mobile varchar(15) NULL,
	proposer_email varchar(100) NULL,
	sum_assured numeric(15, 2) NOT NULL,
	policy_ceasing_age_term int4 NOT NULL,
	payment_frequency policy_issue."premium_frequency_enum" NOT NULL,
	base_premium numeric(12, 2) NOT NULL,
	gst_amount numeric(10, 2) NOT NULL,
	total_payable numeric(12, 2) NOT NULL,
	maturity_value numeric(15, 2) NULL,
	bonus_rate numeric(5, 2) NULL,
	channel policy_issue."channel_enum" NOT NULL,
	status policy_issue."quote_status_enum" DEFAULT 'GENERATED'::policy_issue.quote_status_enum NOT NULL,
	converted_proposal_id int8 NULL,
	pdf_document_id varchar(50) NULL,
	created_by int8 NOT NULL,
	created_at timestamp DEFAULT now() NOT NULL,
	updated_at timestamp DEFAULT now() NOT NULL,
	expires_at timestamp NULL,
	deleted_at timestamp NULL,
	"version" int4 DEFAULT 1 NOT NULL,
	metadata jsonb NULL,
	search_vector tsvector NULL,
	rebate numeric(12, 2) NULL,
	spouse_dob date NULL
	CONSTRAINT chk_quote_premium_positive CHECK ((base_premium > (0)::numeric)),
	CONSTRAINT chk_quote_sa_positive CHECK ((sum_assured > (0)::numeric)),
	CONSTRAINT chk_quote_term_positive CHECK ((policy_ceasing_age_term > 0)),
	CONSTRAINT quote_pkey PRIMARY KEY (quote_id),
	CONSTRAINT quote_quote_ref_number_key UNIQUE (quote_ref_number),
	CONSTRAINT quote_product_code_fkey FOREIGN KEY (product_code) REFERENCES policy_issue.product_catalog(product_code)
);
CREATE INDEX idx_quote_created_at ON policy_issue.quote USING btree (created_at) WHERE (deleted_at IS NULL);
CREATE INDEX idx_quote_customer ON policy_issue.quote USING btree (customer_id) WHERE (customer_id IS NOT NULL);
CREATE INDEX idx_quote_ref_number ON policy_issue.quote USING btree (quote_ref_number);
CREATE INDEX idx_quote_status ON policy_issue.quote USING btree (status) WHERE (deleted_at IS NULL);
COMMENT ON TABLE policy_issue."quote" IS 'E-002: Premium quote records. BR-POL-001, BR-POL-002, BR-POL-003';

-- Column comments

COMMENT ON COLUMN policy_issue."quote".customer_id IS 'Customer ID if quote is linked to existing customer';


-- policy_issue.proposal_agent definition

-- Drop table

-- DROP TABLE policy_issue.proposal_agent;

CREATE TABLE policy_issue.proposal_agent (
	proposal_agent_id bigserial NOT NULL,
	proposal_id int8 NOT NULL,
	agent_id int8 NOT NULL,
	agent_code varchar(30) NOT NULL,
	agent_salutation varchar(10) NULL,
	agent_name varchar(200) NULL,
	agent_mobile varchar(15) NULL,
	agent_email varchar(100) NULL,
	agent_landline varchar(15) NULL,
	agent_std_code varchar(10) NULL,
	receives_correspondence bool DEFAULT false NOT NULL,
	opportunity_id varchar(50) NULL,
	created_at timestamptz DEFAULT now() NOT NULL,
	updated_at timestamptz DEFAULT now() NOT NULL,
	CONSTRAINT proposal_agent_pkey PRIMARY KEY (proposal_agent_id),
	CONSTRAINT uq_proposal_agent UNIQUE (proposal_id),
	CONSTRAINT proposal_agent_proposal_id_fkey FOREIGN KEY (proposal_id) REFERENCES policy_issue.proposals(proposal_id) ON DELETE CASCADE
);
CREATE INDEX idx_agent_proposal ON policy_issue.proposal_agent USING btree (proposal_id);


-- policy_issue.proposal_approval definition

-- Drop table

-- DROP TABLE policy_issue.proposal_approval;

CREATE TABLE policy_issue.proposal_approval (
	approval_id int8 DEFAULT nextval('policy_issue.policy_issue_seq'::regclass) NOT NULL,
	proposal_id int8 NOT NULL,
	approval_level int4 NULL, -- 1, 2, or 3 based on SA bracket. BR-POL-016
	approver_role varchar(50) NULL,
	approval_routing_rule_id int8 NULL,
	approver_decision policy_issue."approver_decision_enum" NULL,
	approver_decision_by int8 NULL,
	approver_decision_at timestamptz NULL,
	approver_comments text NULL,
	approver_rejection_reason text NULL,
	assigned_approver_id int8 NULL,
	approval_assigned_at timestamptz NULL,
	approval_due_date date NULL,
	approval_reminder_sent bool DEFAULT false NULL,
	approval_reminder_count int4 DEFAULT 0 NULL,
	updated_at timestamp NULL,
	created_at timestamp NULL,
	CONSTRAINT chk_approver_rejection_comments CHECK ((((approver_decision = 'REJECTED'::policy_issue.approver_decision_enum) AND (approver_comments IS NOT NULL)) OR ((approver_decision IS NULL) OR (approver_decision <> 'REJECTED'::policy_issue.approver_decision_enum)))),
	CONSTRAINT proposal_approval_approval_level_check CHECK (((approval_level >= 1) AND (approval_level <= 3))),
	CONSTRAINT proposal_approval_pkey PRIMARY KEY (approval_id),
	CONSTRAINT uq_proposal_approval UNIQUE (proposal_id),
	CONSTRAINT proposal_approval_proposal_id_fkey FOREIGN KEY (proposal_id) REFERENCES policy_issue.proposals(proposal_id) ON DELETE CASCADE
);
CREATE INDEX idx_proposal_approval_assigned ON policy_issue.proposal_approval USING btree (assigned_approver_id) WHERE (assigned_approver_id IS NOT NULL);
CREATE INDEX idx_proposal_approval_level ON policy_issue.proposal_approval USING btree (approval_level) WHERE (approval_level IS NOT NULL);
CREATE INDEX idx_proposal_approval_proposal ON policy_issue.proposal_approval USING btree (proposal_id);
COMMENT ON TABLE policy_issue.proposal_approval IS 'E-007E: Approval phase data. BR-POL-016';

-- Column comments

COMMENT ON COLUMN policy_issue.proposal_approval.approval_level IS '1, 2, or 3 based on SA bracket. BR-POL-016';

-- Table Triggers

create trigger trg_proposal_approval_updated_at before
update
    on
    policy_issue.proposal_approval for each row execute function policy_issue.update_updated_at_column();


-- policy_issue.proposal_audit_log definition

-- Drop table

-- DROP TABLE policy_issue.proposal_audit_log;

CREATE TABLE policy_issue.proposal_audit_log (
	audit_id int8 DEFAULT nextval('policy_issue.policy_issue_seq'::regclass) NOT NULL,
	proposal_id int8 NOT NULL,
	entity_type varchar(50) NOT NULL,
	entity_id int8 NOT NULL,
	field_name varchar(100) NOT NULL,
	old_value text NULL,
	new_value text NULL,
	change_type policy_issue."change_type_enum" NOT NULL,
	changed_by int8 NOT NULL,
	changed_at timestamptz DEFAULT now() NOT NULL,
	change_reason text NULL,
	metadata jsonb NULL,
	CONSTRAINT proposal_audit_log_pkey PRIMARY KEY (audit_id),
	CONSTRAINT proposal_audit_log_proposal_id_fkey FOREIGN KEY (proposal_id) REFERENCES policy_issue.proposals(proposal_id) ON DELETE CASCADE
);
CREATE INDEX idx_audit_proposal ON policy_issue.proposal_audit_log USING btree (proposal_id);


-- policy_issue.proposal_data_entry definition

-- Drop table

-- DROP TABLE policy_issue.proposal_data_entry;

CREATE TABLE policy_issue.proposal_data_entry (
	data_entry_id int8 DEFAULT nextval('policy_issue.policy_issue_seq'::regclass) NOT NULL,
	proposal_id int8 NOT NULL,
	policy_taken_under policy_issue."policy_taken_under_enum" NULL,
	age_proof_type policy_issue."age_proof_type_enum" NULL,
	aadhaar_photo_document_id varchar(50) NULL,
	subsequent_payment_mode policy_issue."subsequent_payment_mode_enum" NULL,
	employment_type varchar(50) NULL,
	employer_name varchar(200) NULL,
	designation varchar(100) NULL,
	pao_code varchar(30) NULL,
	ddo_code varchar(30) NULL,
	ddo_mobile_no varchar(15) NULL,
	ddo_designation varchar(100) NULL,
	ddo_email varchar(100) NULL,
	ddo_location varchar(200) NULL,
	date_of_joining date NULL,
	insured_details_complete bool DEFAULT false NULL,
	nominee_details_complete bool DEFAULT false NULL,
	medical_details_complete bool DEFAULT false NULL,
	declaration_complete bool DEFAULT false NULL,
	proposer_details_complete bool DEFAULT false NULL,
	policy_details_complete bool DEFAULT false NULL,
	agent_details_complete bool DEFAULT false NULL,
	documents_complete bool DEFAULT false NULL,
	data_entry_by int8 NULL,
	data_entry_started_at timestamptz NULL,
	data_entry_completed_at timestamptz NULL,
	data_entry_status varchar(20) DEFAULT 'IN_PROGRESS'::character varying NULL,
	created_at timestamp NULL,
	updated_at timestamp NULL,
	assigned_to int8 NULL,
	assignment_comments varchar(100) NULL,
	CONSTRAINT proposal_data_entry_pkey PRIMARY KEY (data_entry_id),
	CONSTRAINT uq_proposal_data_entry UNIQUE (proposal_id),
	CONSTRAINT proposal_data_entry_proposal_id_fkey FOREIGN KEY (proposal_id) REFERENCES policy_issue.proposals(proposal_id) ON DELETE CASCADE
);
CREATE INDEX idx_proposal_data_entry_proposal ON policy_issue.proposal_data_entry USING btree (proposal_id);
CREATE INDEX idx_proposal_data_entry_status ON policy_issue.proposal_data_entry USING btree (data_entry_status);
COMMENT ON TABLE policy_issue.proposal_data_entry IS 'E-007B: Data entry phase data captured by CPC operators';

-- Table Triggers

create trigger trg_proposal_data_entry_updated_at before
update
    on
    policy_issue.proposal_data_entry for each row execute function policy_issue.update_updated_at_column();


-- policy_issue.proposal_document_ref definition

-- Drop table

-- DROP TABLE policy_issue.proposal_document_ref;

CREATE TABLE policy_issue.proposal_document_ref (
	doc_ref_id int8 DEFAULT nextval('policy_issue.policy_issue_seq'::regclass) NOT NULL,
	proposal_id int8 NOT NULL,
	document_id varchar(50) NOT NULL,
	document_type policy_issue."document_type_enum" NOT NULL,
	file_name varchar(200) NULL,
	file_size_bytes int8 NULL,
	mime_type varchar(100) NULL,
	uploaded_by int8 NOT NULL,
	uploaded_at timestamptz DEFAULT now() NOT NULL,
	"version" int4 DEFAULT 1 NOT NULL,
	"comments" text NULL,
	deleted_at timestamptz NULL,
	document_date date NULL,
	CONSTRAINT proposal_document_ref_pkey PRIMARY KEY (doc_ref_id),
	CONSTRAINT proposal_document_ref_proposal_id_fkey FOREIGN KEY (proposal_id) REFERENCES policy_issue.proposals(proposal_id) ON DELETE CASCADE
);
CREATE INDEX idx_doc_ref_proposal ON policy_issue.proposal_document_ref USING btree (proposal_id) WHERE (deleted_at IS NULL);
COMMENT ON TABLE policy_issue.proposal_document_ref IS 'E-016: Document references uploaded for proposal';


-- policy_issue.proposal_enhanced_medical definition

-- Drop table

-- DROP TABLE policy_issue.proposal_enhanced_medical;

CREATE TABLE policy_issue.proposal_enhanced_medical (
	enhanced_medical_id int8 DEFAULT nextval('policy_issue.policy_issue_seq'::regclass) NOT NULL,
	proposal_id int8 NOT NULL,
	insured_index int4 DEFAULT 1 NOT NULL,
	tests_investigations bool DEFAULT false NOT NULL,
	diabetes bool DEFAULT false NOT NULL,
	blood_pressure bool DEFAULT false NOT NULL,
	oncologist_visit bool DEFAULT false NOT NULL,
	ailment_over_1_week bool DEFAULT false NOT NULL,
	thyroid bool DEFAULT false NOT NULL,
	angioplasty_surgery bool DEFAULT false NOT NULL,
	eye_ear_nose bool DEFAULT false NOT NULL,
	anaemia_blood bool DEFAULT false NOT NULL,
	musculoskeletal bool DEFAULT false NOT NULL,
	female_abortion_miscarriage bool DEFAULT false NULL,
	female_gynaecological bool DEFAULT false NULL,
	female_reproductive bool DEFAULT false NULL,
	habit_smoke_tobacco policy_issue."habit_frequency_enum" DEFAULT 'NO'::policy_issue.habit_frequency_enum NULL,
	habit_alcohol policy_issue."habit_frequency_enum" DEFAULT 'NO'::policy_issue.habit_frequency_enum NULL,
	habit_drugs policy_issue."habit_frequency_enum" DEFAULT 'NO'::policy_issue.habit_frequency_enum NULL,
	habit_adverse policy_issue."habit_frequency_enum" DEFAULT 'NO'::policy_issue.habit_frequency_enum NULL,
	created_at timestamptz DEFAULT now() NOT NULL,
	updated_at timestamptz DEFAULT now() NOT NULL,
	CONSTRAINT proposal_enhanced_medical_insured_index_check CHECK ((insured_index = ANY (ARRAY[1, 2]))),
	CONSTRAINT proposal_enhanced_medical_pkey PRIMARY KEY (enhanced_medical_id),
	CONSTRAINT uq_proposal_enhanced_medical UNIQUE (proposal_id, insured_index),
	CONSTRAINT proposal_enhanced_medical_proposal_id_fkey FOREIGN KEY (proposal_id) REFERENCES policy_issue.proposals(proposal_id) ON DELETE CASCADE
);
CREATE INDEX idx_enhanced_medical_proposal ON policy_issue.proposal_enhanced_medical USING btree (proposal_id);


-- policy_issue.proposal_existing_policy definition

-- Drop table

-- DROP TABLE policy_issue.proposal_existing_policy;

CREATE TABLE policy_issue.proposal_existing_policy (
	existing_policy_id int8 DEFAULT nextval('policy_issue.policy_issue_seq'::regclass) NOT NULL,
	proposal_id int8 NOT NULL,
	policy_category policy_issue."policy_category_enum" NOT NULL,
	policy_number varchar(30) NULL,
	company_name varchar(200) NULL,
	sum_assured numeric(15, 2) NULL,
	details text NULL,
	created_at timestamptz DEFAULT now() NOT NULL,
	updated_at timestamptz DEFAULT now() NOT NULL,
	CONSTRAINT chk_existing_sa_positive CHECK (((sum_assured IS NULL) OR (sum_assured > (0)::numeric))),
	CONSTRAINT proposal_existing_policy_pkey PRIMARY KEY (existing_policy_id),
	CONSTRAINT proposal_existing_policy_proposal_id_fkey FOREIGN KEY (proposal_id) REFERENCES policy_issue.proposals(proposal_id) ON DELETE CASCADE
);


-- policy_issue.proposal_huf_member definition

-- Drop table

-- DROP TABLE policy_issue.proposal_huf_member;

CREATE TABLE policy_issue.proposal_huf_member (
	huf_member_id int8 DEFAULT nextval('policy_issue.policy_issue_seq'::regclass) NOT NULL,
	proposal_id int8 NOT NULL,
	is_financed_huf bool DEFAULT false NOT NULL,
	karta_name varchar(200) NULL,
	huf_pan varchar(20) NULL,
	life_assured_different_from_karta bool DEFAULT false NULL,
	karta_different_reason text NULL,
	member_name varchar(200) NOT NULL,
	member_relationship varchar(30) NOT NULL,
	member_age int4 NOT NULL,
	created_at timestamptz DEFAULT now() NOT NULL,
	updated_at timestamptz DEFAULT now() NOT NULL,
	is_active bool DEFAULT true NOT NULL,
	CONSTRAINT chk_member_age_positive CHECK (((member_age >= 0))),
	CONSTRAINT proposal_huf_member_pkey PRIMARY KEY (huf_member_id),
	CONSTRAINT proposal_huf_member_unique UNIQUE (proposal_id, member_name, member_relationship),
	CONSTRAINT proposal_huf_member_proposal_id_fkey FOREIGN KEY (proposal_id) REFERENCES policy_issue.proposals(proposal_id) ON DELETE CASCADE
);
CREATE INDEX idx_huf_proposal ON policy_issue.proposal_huf_member (proposal_id);

-- policy_issue.proposal_indexing definition

-- Drop table

-- DROP TABLE policy_issue.proposal_indexing;

CREATE TABLE policy_issue.proposal_indexing (
	indexing_id int8 DEFAULT nextval('policy_issue.policy_issue_seq'::regclass) NOT NULL,
	proposal_id int8 NOT NULL,
	declaration_date date NOT NULL, -- Date of declaration. VAL-POL-024
	receipt_date date NOT NULL, -- Application receipt date. VAL-POL-025
	indexing_date date NOT NULL,
	proposal_date date NOT NULL,
	po_code varchar(20) NOT NULL,
	issue_circle varchar(50) NULL,
	issue_ho varchar(50) NULL,
	issue_post_office varchar(50) NULL,
	first_premium_paid bool DEFAULT false NULL,
	bulk_upload_batch_id int8 NULL,
	bulk_upload_row_number int4 NULL,
	indexed_by int8 NOT NULL,
	indexed_at timestamp DEFAULT now() NOT NULL,
	updated_at timestamp NULL,
	collected_by int8 NULL,
	proposer_date_of_birth date NULL,
	spouse_dob date NULL,
	proposer_first_name varchar(100) NULL,
	proposer_middle_name varchar(100) NULL,
	proposer_last_name varchar(100) NULL,
	issue_circle_id int8 NULL,
	issue_ho_id int8 NULL,
	issue_post_office_id int8 NULL,
	CONSTRAINT chk_date_chain CHECK (((declaration_date <= receipt_date) AND (receipt_date <= indexing_date) AND (indexing_date <= proposal_date))),
	CONSTRAINT proposal_indexing_pkey PRIMARY KEY (indexing_id),
	CONSTRAINT uq_proposal_indexing UNIQUE (proposal_id),
	CONSTRAINT proposal_indexing_bulk_upload_batch_id_fkey FOREIGN KEY (bulk_upload_batch_id) REFERENCES policy_issue.bulk_upload_batch(batch_id),
	CONSTRAINT proposal_indexing_proposals_fk FOREIGN KEY (proposal_id) REFERENCES policy_issue.proposals(proposal_id)
);
CREATE INDEX idx_proposal_indexing_dates ON policy_issue.proposal_indexing USING btree (proposal_date);
CREATE INDEX idx_proposal_indexing_po_code ON policy_issue.proposal_indexing USING btree (po_code);
CREATE INDEX idx_proposal_indexing_proposal ON policy_issue.proposal_indexing USING btree (proposal_id);
COMMENT ON TABLE policy_issue.proposal_indexing IS 'E-007A: Indexing phase data. BR-POL-018 (Date Chain), VAL-POL-001';

-- Column comments

COMMENT ON COLUMN policy_issue.proposal_indexing.declaration_date IS 'Date of declaration. VAL-POL-024';
COMMENT ON COLUMN policy_issue.proposal_indexing.receipt_date IS 'Application receipt date. VAL-POL-025';

-- Table Triggers

create trigger trg_proposal_indexing_updated_at before
update
    on
    policy_issue.proposal_indexing for each row execute function policy_issue.update_updated_at_column();


-- policy_issue.proposal_insured definition

-- Drop table

-- DROP TABLE policy_issue.proposal_insured;

CREATE TABLE policy_issue.proposal_insured (
	insured_id int8 DEFAULT nextval('policy_issue.policy_issue_seq'::regclass) NOT NULL,
	proposal_id int8 NOT NULL,
	salutation policy_issue."salutation_enum" NULL,
	first_name varchar(100) NOT NULL,
	middle_name varchar(100) NULL,
	last_name varchar(100) NOT NULL,
	gender policy_issue."gender_enum" NOT NULL,
	date_of_birth date NOT NULL,
	marital_status policy_issue."marital_status_enum" NULL,
	created_at timestamp DEFAULT now() NOT NULL,
	updated_at timestamp DEFAULT now() NOT NULL,
	insured_id1 bigserial NOT NULL,
	age_proof_id varchar(120) NULL,
	age_proof_type policy_issue."age_proof_type_enum" NULL,
	age_proof_document_id varchar(50) NULL,
	husband_name varchar(100) NULL,
	father_name varchar(100) NULL,
	nationality varchar(20) NULL,
	policy_taken_under policy_issue."policy_taken_under_enum" NULL,
	created_by int8 NULL,
	updated_by int8 NULL,
	customer_id int8 NULL,
	CONSTRAINT proposal_insured_pk PRIMARY KEY (insured_id1),
	CONSTRAINT uq_proposal_insured UNIQUE (proposal_id),
	CONSTRAINT proposal_insured_proposal_id_fkey FOREIGN KEY (proposal_id) REFERENCES policy_issue.proposals(proposal_id) ON DELETE CASCADE
);
COMMENT ON TABLE policy_issue.proposal_insured IS 'E-007G: Insured person detailed information';


-- policy_issue.proposal_issuance definition

-- Drop table

-- DROP TABLE policy_issue.proposal_issuance;

CREATE TABLE policy_issue.proposal_issuance (
	issuance_id int8 DEFAULT nextval('policy_issue.policy_issue_seq'::regclass) NOT NULL,
	proposal_id int8 NOT NULL,
	policy_number varchar(30) NULL, -- Generated policy number. FR-POL-023
	policy_issue_date date NULL,
	acceptance_date date NULL,
	policy_commencement_date date NULL,
	maturity_date date NULL,
	bond_generated bool DEFAULT false NULL,
	bond_document_id varchar(50) NULL,
	bond_generated_at timestamptz NULL,
	bond_generated_by int8 NULL,
	dispatch_date date NULL,
	delivery_date date NULL,
	dispatch_method varchar(20) NULL,
	tracking_number varchar(50) NULL,
	flc_start_date date NULL, -- Free look period start. BR-POL-021, BR-POL-028
	flc_end_date date NULL,
	flc_status policy_issue."flc_status_enum" NULL,
	flc_config_id int8 NULL,
	flc_cancel_requested_at timestamptz NULL,
	flc_cancel_reason text NULL,
	flc_cancel_refund_amount numeric(12, 2) NULL,
	flc_cancel_processed_at timestamptz NULL,
	commission_triggered bool DEFAULT false NULL,
	commission_triggered_at timestamptz NULL,
	updated_at timestamp NULL,
	pm_signal_status varchar(20) DEFAULT 'PENDING'::character varying NOT NULL, -- Tracks whether the PM SignalWithStart for this policy has been delivered. PENDING = not yet confirmed; SENT = SignalWithStart succeeded; FAILED = retries exhausted.
	pm_signal_sent_at timestamptz NULL, -- Timestamp when SignalWithStart returned successfully.
	pm_signal_attempts int4 DEFAULT 0 NOT NULL, -- Total number of SignalWithStart attempts made (incremented each time the activity runs).
	pm_signal_last_error text NULL, -- Last error string from a failed SignalWithStart attempt. Cleared on success.
	pm_plw_workflow_id varchar(100) NULL, -- Temporal workflow ID of the PM lifecycle workflow (e.g. plw-PLI/2026/000001). Set on success.
	CONSTRAINT chk_flc_dates CHECK (((flc_end_date IS NULL) OR (flc_start_date IS NULL) OR (flc_end_date > flc_start_date))),
	CONSTRAINT chk_pm_signal_status CHECK (((pm_signal_status)::text = ANY ((ARRAY['PENDING'::character varying, 'SENT'::character varying, 'FAILED'::character varying])::text[]))),
	CONSTRAINT chk_policy_number_on_issued CHECK (((policy_number IS NOT NULL) OR (policy_number IS NULL))),
	CONSTRAINT proposal_issuance_pkey PRIMARY KEY (issuance_id),
	CONSTRAINT proposal_issuance_policy_number_key UNIQUE (policy_number),
	CONSTRAINT uq_proposal_issuance UNIQUE (proposal_id),
	CONSTRAINT proposal_issuance_flc_config_id_fkey FOREIGN KEY (flc_config_id) REFERENCES policy_issue.free_look_config(config_id),
	CONSTRAINT proposal_issuance_proposal_id_fkey FOREIGN KEY (proposal_id) REFERENCES policy_issue.proposals(proposal_id) ON DELETE CASCADE
);
CREATE INDEX idx_issuance_pm_signal_pending ON policy_issue.proposal_issuance USING btree (policy_issue_date) WHERE ((pm_signal_status)::text = ANY ((ARRAY['PENDING'::character varying, 'FAILED'::character varying])::text[]));
CREATE INDEX idx_proposal_issuance_flc ON policy_issue.proposal_issuance USING btree (flc_status) WHERE (flc_status = 'ACTIVE'::policy_issue.flc_status_enum);
CREATE INDEX idx_proposal_issuance_policy_number ON policy_issue.proposal_issuance USING btree (policy_number) WHERE (policy_number IS NOT NULL);
CREATE INDEX idx_proposal_issuance_proposal ON policy_issue.proposal_issuance USING btree (proposal_id);
COMMENT ON TABLE policy_issue.proposal_issuance IS 'E-007F: Issuance and post-issuance phase data. BR-POL-021, BR-POL-023';

-- Column comments

COMMENT ON COLUMN policy_issue.proposal_issuance.policy_number IS 'Generated policy number. FR-POL-023';
COMMENT ON COLUMN policy_issue.proposal_issuance.flc_start_date IS 'Free look period start. BR-POL-021, BR-POL-028';
COMMENT ON COLUMN policy_issue.proposal_issuance.pm_signal_status IS 'Tracks whether the PM SignalWithStart for this policy has been delivered. PENDING = not yet confirmed; SENT = SignalWithStart succeeded; FAILED = retries exhausted.';
COMMENT ON COLUMN policy_issue.proposal_issuance.pm_signal_sent_at IS 'Timestamp when SignalWithStart returned successfully.';
COMMENT ON COLUMN policy_issue.proposal_issuance.pm_signal_attempts IS 'Total number of SignalWithStart attempts made (incremented each time the activity runs).';
COMMENT ON COLUMN policy_issue.proposal_issuance.pm_signal_last_error IS 'Last error string from a failed SignalWithStart attempt. Cleared on success.';
COMMENT ON COLUMN policy_issue.proposal_issuance.pm_plw_workflow_id IS 'Temporal workflow ID of the PM lifecycle workflow (e.g. plw-PLI/2026/000001). Set on success.';

-- Table Triggers

create trigger trg_proposal_issuance_updated_at before
update
    on
    policy_issue.proposal_issuance for each row execute function policy_issue.update_updated_at_column();


-- policy_issue.proposal_medical definition

-- Drop table

-- DROP TABLE policy_issue.proposal_medical;

CREATE TABLE policy_issue.proposal_medical (
	proposal_medical_id int8 DEFAULT nextval('policy_issue.policy_issue_seq'::regclass) NOT NULL,
	proposal_id int8 NOT NULL,
	is_medical_required bool NULL,
	medical_status policy_issue."medical_status_enum" NULL,
	medical_sa_threshold numeric(15, 2) NULL,
	medical_appointment_id varchar(50) NULL,
	medical_appointment_date date NULL,
	medical_appointment_status varchar(20) NULL,
	medical_facility_id int8 NULL,
	medical_facility_name varchar(200) NULL,
	medical_examiner_id int8 NULL, -- ID of assigned medical examiner/doctor from Medical Appointment Service
	medical_examiner_name varchar(200) NULL,
	medical_examiner_license varchar(50) NULL,
	medical_certificate_date date NULL, -- Medical exam date. BR-POL-019 (60 day validity)
	medical_certificate_valid_until date NULL,
	medical_report_document_id varchar(50) NULL,
	medical_decision varchar(20) NULL,
	medical_decision_by int8 NULL,
	medical_decision_at timestamptz NULL,
	medical_decision_comments text NULL,
	medical_rejection_reason text NULL,
	medical_requested_at timestamptz NULL,
	medical_completed_at timestamptz NULL,
	CONSTRAINT chk_medical_cert_validity CHECK (((medical_certificate_date IS NULL) OR (medical_certificate_valid_until IS NULL) OR (medical_certificate_valid_until >= medical_certificate_date))),
	CONSTRAINT proposal_medical_pkey PRIMARY KEY (proposal_medical_id),
	CONSTRAINT uq_proposal_medical UNIQUE (proposal_id),
	CONSTRAINT proposal_medical_proposal_id_fkey FOREIGN KEY (proposal_id) REFERENCES policy_issue.proposals(proposal_id) ON DELETE CASCADE
);
CREATE INDEX idx_proposal_medical_examiner ON policy_issue.proposal_medical USING btree (medical_examiner_id) WHERE (medical_examiner_id IS NOT NULL);
CREATE INDEX idx_proposal_medical_proposal ON policy_issue.proposal_medical USING btree (proposal_id);
CREATE INDEX idx_proposal_medical_status ON policy_issue.proposal_medical USING btree (medical_status) WHERE (medical_status IS NOT NULL);
COMMENT ON TABLE policy_issue.proposal_medical IS 'E-007D: Medical examination phase data. BR-POL-013, BR-POL-019';

-- Column comments

COMMENT ON COLUMN policy_issue.proposal_medical.medical_examiner_id IS 'ID of assigned medical examiner/doctor from Medical Appointment Service';
COMMENT ON COLUMN policy_issue.proposal_medical.medical_certificate_date IS 'Medical exam date. BR-POL-019 (60 day validity)';

-- Table Triggers

create trigger trg_proposal_medical_updated_at before
update
    on
    policy_issue.proposal_medical for each row execute function policy_issue.update_updated_at_column();


-- policy_issue.proposal_medical_info definition

-- Drop table

-- DROP TABLE policy_issue.proposal_medical_info;

CREATE TABLE policy_issue.proposal_medical_info (
	medical_info_id int8 DEFAULT nextval('policy_issue.policy_issue_seq'::regclass) NOT NULL,
	proposal_id int8 NOT NULL,
	insured_index int4 DEFAULT 1 NOT NULL,
	is_sound_health bool DEFAULT true NOT NULL,
	disease_tb bool DEFAULT false NOT NULL,
	disease_cancer bool DEFAULT false NOT NULL,
	disease_paralysis bool DEFAULT false NOT NULL,
	disease_insanity bool DEFAULT false NOT NULL,
	disease_heart_lungs bool DEFAULT false NOT NULL,
	disease_kidney bool DEFAULT false NOT NULL,
	disease_brain bool DEFAULT false NOT NULL,
	disease_hiv bool DEFAULT false NOT NULL,
	disease_hepatitis_b bool DEFAULT false NOT NULL,
	disease_epilepsy bool DEFAULT false NOT NULL,
	disease_nervous bool DEFAULT false NOT NULL,
	disease_liver bool DEFAULT false NOT NULL,
	disease_leprosy bool DEFAULT false NOT NULL,
	disease_physical_deformity bool DEFAULT false NOT NULL,
	disease_other bool DEFAULT false NOT NULL,
	disease_details text NULL,
	family_hereditary bool DEFAULT false NOT NULL,
	family_hereditary_details text NULL,
	medical_leave_3yr bool DEFAULT false NOT NULL,
	leave_kind varchar(50) NULL,
	leave_period varchar(50) NULL,
	leave_ailment varchar(200) NULL,
	hospital_name varchar(200) NULL,
	hospitalization_from date NULL,
	hospitalization_to date NULL,
	physical_deformity bool DEFAULT false NOT NULL,
	deformity_type policy_issue."deformity_type_enum" NULL,
	family_doctor_name varchar(200) NULL,
	created_at timestamptz DEFAULT now() NOT NULL,
	updated_at timestamptz DEFAULT now() NOT NULL,
	CONSTRAINT proposal_medical_info_insured_index_check CHECK ((insured_index = ANY (ARRAY[1, 2]))),
	CONSTRAINT proposal_medical_info_pkey PRIMARY KEY (medical_info_id),
	CONSTRAINT uq_proposal_insured_medical UNIQUE (proposal_id, insured_index),
	CONSTRAINT proposal_medical_info_proposal_id_fkey FOREIGN KEY (proposal_id) REFERENCES policy_issue.proposals(proposal_id) ON DELETE CASCADE
);
CREATE INDEX idx_medical_info_proposal ON policy_issue.proposal_medical_info USING btree (proposal_id);


-- policy_issue.proposal_missing_documents definition

-- Drop table

-- DROP TABLE policy_issue.proposal_missing_documents;

CREATE TABLE policy_issue.proposal_missing_documents (
	missing_doc_id int8 DEFAULT nextval('policy_issue.policy_issue_seq'::regclass) NOT NULL,
	proposal_id int8 NOT NULL,
	document_type policy_issue."document_type_enum" NOT NULL,
	document_description varchar(200) NULL,
	stage policy_issue."missing_document_stage_enum" NOT NULL, -- Stage where missing document was identified: QC_REVIEW or APPROVAL
	noted_by int8 NOT NULL, -- User ID (QC or Approver) who noted the missing document
	noted_at timestamptz DEFAULT now() NOT NULL,
	notes text NULL,
	status policy_issue."missing_document_status_enum" DEFAULT 'PENDING'::policy_issue.missing_document_status_enum NOT NULL, -- PENDING, UPLOADED, or WAIVED
	resolved_by int8 NULL,
	resolved_at timestamp NULL,
	resolution_notes text NULL,
	uploaded_document_id int8 NULL,
	waived bool DEFAULT false NULL,
	waived_by int8 NULL,
	waived_at timestamp NULL,
	waiver_reason text NULL,
	created_at timestamp DEFAULT now() NOT NULL,
	updated_at timestamp DEFAULT now() NOT NULL,
	CONSTRAINT proposal_missing_documents_pkey PRIMARY KEY (missing_doc_id),
	CONSTRAINT proposal_missing_documents_unique UNIQUE (proposal_id, document_type, stage),
	CONSTRAINT proposal_missing_documents_proposal_id_fkey FOREIGN KEY (proposal_id) REFERENCES policy_issue.proposals(proposal_id) ON DELETE CASCADE,
	CONSTRAINT proposal_missing_documents_uploaded_document_id_fkey FOREIGN KEY (uploaded_document_id) REFERENCES policy_issue.proposal_document_ref(doc_ref_id)
);
CREATE INDEX idx_missing_doc_proposal ON policy_issue.proposal_missing_documents USING btree (proposal_id);
CREATE INDEX idx_missing_doc_stage ON policy_issue.proposal_missing_documents USING btree (stage, status);
COMMENT ON TABLE policy_issue.proposal_missing_documents IS 'E-017: Missing documents noted during QC/Approval review';

-- Column comments

COMMENT ON COLUMN policy_issue.proposal_missing_documents.stage IS 'Stage where missing document was identified: QC_REVIEW or APPROVAL';
COMMENT ON COLUMN policy_issue.proposal_missing_documents.noted_by IS 'User ID (QC or Approver) who noted the missing document';
COMMENT ON COLUMN policy_issue.proposal_missing_documents.status IS 'PENDING, UPLOADED, or WAIVED';

-- Table Triggers

create trigger trg_proposal_missing_docs_updated_at before
update
    on
    policy_issue.proposal_missing_documents for each row execute function policy_issue.update_updated_at_column();


-- policy_issue.proposal_mwpa_trustee definition

-- Drop table

-- DROP TABLE policy_issue.proposal_mwpa_trustee;

CREATE TABLE policy_issue.proposal_mwpa_trustee (
	trustee_id int8 DEFAULT nextval('policy_issue.policy_issue_seq'::regclass) NOT NULL,
	proposal_id int8 NOT NULL,
	trust_type policy_issue."trust_type_enum" NOT NULL,
	trustee_name varchar(200) NOT NULL,
	trustee_dob date NULL,
	relationship varchar(30) NULL,
	address text NULL,
	created_at timestamptz DEFAULT now() NOT NULL,
	updated_at timestamptz DEFAULT now() NOT NULL,
	is_active bool DEFAULT true NOT NULL,
	CONSTRAINT proposal_mwpa_trustee_pkey PRIMARY KEY (trustee_id),
	CONSTRAINT uq_proposal_mwpa_trustee UNIQUE (proposal_id),
	CONSTRAINT proposal_mwpa_trustee_proposal_id_fkey FOREIGN KEY (proposal_id) REFERENCES policy_issue.proposals(proposal_id) ON DELETE CASCADE
);


-- policy_issue.proposal_nominee definition

-- Drop table

-- DROP TABLE policy_issue.proposal_nominee;

CREATE TABLE policy_issue.proposal_nominee (
	nominee_id int8 DEFAULT nextval('policy_issue.policy_issue_seq'::regclass) NOT NULL,
	proposal_id int8 NOT NULL,
	salutation policy_issue."salutation_enum" NULL,
	first_name varchar(100) NOT NULL,
	middle_name varchar(100) NULL,
	last_name varchar(100) NOT NULL,
	gender policy_issue."gender_enum" NOT NULL,
	date_of_birth date NOT NULL,
	is_minor bool DEFAULT false NOT NULL,
	relationship policy_issue."relationship_enum" NOT NULL,
	share_percentage numeric(5, 2) NOT NULL,
	address_line1 varchar(200) NULL,
	city varchar(100) NULL,
	state varchar(50) NULL,
	pin_code varchar(10) NULL,
	phone varchar(15) NULL,
	email varchar(100) NULL,
	appointee_name varchar(200) NULL,
	appointee_relationship varchar(30) NULL,
	appointee_dob date NULL,
	appointee_address text NULL,
	created_at timestamptz DEFAULT now() NOT NULL,
	updated_at timestamptz DEFAULT now() NOT NULL,
	deleted_at timestamptz NULL,
	nominee_customer_id int8 NULL,
	policy_number varchar(30) NULL,
	CONSTRAINT chk_minor_appointee CHECK ((((is_minor = true) AND (appointee_name IS NOT NULL) AND (appointee_relationship IS NOT NULL)) OR (is_minor = false))),
	CONSTRAINT chk_share_percentage CHECK (((share_percentage > (0)::numeric) AND (share_percentage <= (100)::numeric))),
	CONSTRAINT proposal_nominee_pkey PRIMARY KEY (nominee_id),
	CONSTRAINT uq_proposal_nominee UNIQUE (proposal_id, nominee_customer_id),
	CONSTRAINT proposal_nominee_proposal_id_fkey FOREIGN KEY (proposal_id) REFERENCES policy_issue.proposals(proposal_id) ON DELETE CASCADE
);
CREATE INDEX idx_nominee_proposal ON policy_issue.proposal_nominee USING btree (proposal_id) WHERE (deleted_at IS NULL);
COMMENT ON TABLE policy_issue.proposal_nominee IS 'E-008: Nominee details. Max 3 per proposal. VAL-POL-003, VAL-POL-004';


-- policy_issue.proposal_payment_mandate definition

-- Drop table

-- DROP TABLE policy_issue.proposal_payment_mandate;

CREATE TABLE policy_issue.proposal_payment_mandate (
	mandate_id int8 DEFAULT nextval('policy_issue.policy_issue_seq'::regclass) NOT NULL,
	proposal_id int8 NOT NULL,
	mandate_type policy_issue."mandate_type_enum" NOT NULL,
	bank_account_number varchar(30) NOT NULL,
	bank_ifsc_code varchar(11) NOT NULL,
	bank_name varchar(100) NULL,
	mandate_reference varchar(50) NULL,
	umrn varchar(30) NULL,
	max_amount numeric(12, 2) NOT NULL,
	frequency policy_issue."premium_frequency_enum" NOT NULL,
	start_date date NOT NULL,
	end_date date NULL,
	status policy_issue."mandate_status_enum" DEFAULT 'PENDING'::policy_issue.mandate_status_enum NOT NULL,
	created_at timestamptz DEFAULT now() NOT NULL,
	updated_at timestamptz DEFAULT now() NOT NULL,
	CONSTRAINT chk_ifsc_format CHECK (((bank_ifsc_code)::text ~ '^[A-Z]{4}0[A-Z0-9]{6}$'::text)),
	CONSTRAINT chk_mandate_amount_positive CHECK ((max_amount > (0)::numeric)),
	CONSTRAINT proposal_payment_mandate_pkey PRIMARY KEY (mandate_id),
	CONSTRAINT uq_proposal_mandate UNIQUE (proposal_id),
	CONSTRAINT proposal_payment_mandate_proposal_id_fkey FOREIGN KEY (proposal_id) REFERENCES policy_issue.proposals(proposal_id) ON DELETE CASCADE
);


-- policy_issue.proposal_proposer definition

-- Drop table

-- DROP TABLE policy_issue.proposal_proposer;

CREATE TABLE policy_issue.proposal_proposer (
	proposer_id int8 DEFAULT nextval('policy_issue.policy_issue_seq'::regclass) NOT NULL,
	proposal_id int8 NOT NULL,
	customer_id int8 NOT NULL,
	relationship_to_insured policy_issue."proposer_relationship_enum" NOT NULL,
	relationship_details varchar(100) NULL,
	created_at timestamptz DEFAULT now() NOT NULL,
	updated_at timestamptz DEFAULT now() NOT NULL,
	CONSTRAINT proposal_proposer_pkey PRIMARY KEY (proposer_id),
	CONSTRAINT uq_proposal_proposer UNIQUE (proposal_id),
	CONSTRAINT proposal_proposer_proposal_id_fkey FOREIGN KEY (proposal_id) REFERENCES policy_issue.proposals(proposal_id) ON DELETE CASCADE
);


-- policy_issue.proposal_qc_review definition

-- Drop table

-- DROP TABLE policy_issue.proposal_qc_review;

CREATE TABLE policy_issue.proposal_qc_review (
	qc_review_id int8 DEFAULT nextval('policy_issue.policy_issue_seq'::regclass) NOT NULL,
	proposal_id int8 NOT NULL,
	qr_decision policy_issue."qr_decision_enum" NULL,
	qr_decision_by int8 NULL,
	qr_decision_at timestamptz NULL,
	qr_comments text NULL,
	qc_assigned_to int8 NULL,
	qc_assigned_at timestamptz NULL,
	qc_review_started_at timestamptz NULL,
	qc_review_completed_at timestamptz NULL,
	return_count int4 DEFAULT 0 NULL,
	last_return_reason text NULL,
	last_returned_at timestamptz NULL,
	CONSTRAINT chk_qr_rejection_comments CHECK ((((qr_decision = ANY (ARRAY['REJECTED'::policy_issue.qr_decision_enum, 'RETURNED'::policy_issue.qr_decision_enum])) AND (qr_comments IS NOT NULL)) OR (qr_decision <> ALL (ARRAY['REJECTED'::policy_issue.qr_decision_enum, 'RETURNED'::policy_issue.qr_decision_enum])))),
	CONSTRAINT proposal_qc_review_pkey PRIMARY KEY (qc_review_id),
	CONSTRAINT uq_proposal_qc_review UNIQUE (proposal_id),
	CONSTRAINT proposal_qc_review_proposal_id_fkey FOREIGN KEY (proposal_id) REFERENCES policy_issue.proposals(proposal_id) ON DELETE CASCADE
);
CREATE INDEX idx_proposal_qc_assigned ON policy_issue.proposal_qc_review USING btree (qc_assigned_to) WHERE (qc_assigned_to IS NOT NULL);
CREATE INDEX idx_proposal_qc_decision ON policy_issue.proposal_qc_review USING btree (qr_decision) WHERE (qr_decision IS NOT NULL);
CREATE INDEX idx_proposal_qc_review_proposal ON policy_issue.proposal_qc_review USING btree (proposal_id);
COMMENT ON TABLE policy_issue.proposal_qc_review IS 'E-007C: QC review phase data. BR-POL-017';

-- Table Triggers

create trigger trg_proposal_qc_review_updated_at before
update
    on
    policy_issue.proposal_qc_review for each row execute function policy_issue.update_updated_at_column();


-- policy_issue.proposal_rider definition

-- Drop table

-- DROP TABLE policy_issue.proposal_rider;

CREATE TABLE policy_issue.proposal_rider (
	rider_id int8 DEFAULT nextval('policy_issue.policy_issue_seq'::regclass) NOT NULL,
	proposal_id int8 NOT NULL,
	rider_product_code varchar(20) NOT NULL,
	rider_sum_assured numeric(15, 2) NOT NULL,
	rider_term int4 NOT NULL,
	rider_premium numeric(12, 2) NULL,
	rider_gst numeric(10, 2) NULL,
	is_medical_required bool DEFAULT false NULL,
	status policy_issue."rider_status_enum" DEFAULT 'ACTIVE'::policy_issue.rider_status_enum NOT NULL,
	created_at timestamptz DEFAULT now() NOT NULL,
	updated_at timestamptz DEFAULT now() NOT NULL,
	CONSTRAINT chk_rider_sa_positive CHECK ((rider_sum_assured > (0)::numeric)),
	CONSTRAINT chk_rider_term_positive CHECK ((rider_term > 0)),
	CONSTRAINT proposal_rider_pkey PRIMARY KEY (rider_id),
	CONSTRAINT proposal_rider_proposal_id_fkey FOREIGN KEY (proposal_id) REFERENCES policy_issue.proposals(proposal_id) ON DELETE CASCADE,
	CONSTRAINT proposal_rider_rider_product_code_fkey FOREIGN KEY (rider_product_code) REFERENCES policy_issue.product_catalog(product_code)
);


-- policy_issue.proposal_status_history definition

-- Drop table

-- DROP TABLE policy_issue.proposal_status_history;

CREATE TABLE policy_issue.proposal_status_history (
	history_id int8 DEFAULT nextval('policy_issue.policy_issue_seq'::regclass) NOT NULL,
	proposal_id int8 NOT NULL,
	from_status policy_issue."proposal_status_enum" NULL,
	to_status policy_issue."proposal_status_enum" NOT NULL,
	changed_by int8 NOT NULL,
	changed_at timestamp DEFAULT now() NOT NULL,
	remarks text NULL,
	version_id int4 NOT NULL,
	metadata jsonb NULL,
	assigned_to int8 NULL,
	office_id int8 NULL,
	CONSTRAINT proposal_status_history_pkey PRIMARY KEY (history_id),
	CONSTRAINT proposal_status_history_proposal_id_fkey FOREIGN KEY (proposal_id) REFERENCES policy_issue.proposals(proposal_id) ON DELETE CASCADE
);
CREATE INDEX idx_status_history_proposal ON policy_issue.proposal_status_history USING btree (proposal_id);


-- policy_issue.proposal_first_premium_details definition

-- Drop table

-- DROP TABLE policy_issue.proposal_first_premium_details;

CREATE TABLE policy_issue.proposal_first_premium_details (
	first_prem_id bigserial NOT NULL,
	proposal_id int8 NULL,
	proposal_number varchar(30) NULL,
	first_premium_amount numeric(10, 2) NULL,
	first_premium_amout_paid numeric(10, 2) NULL,
	first_prem_paid_date timestamp NULL,
	first_prem_receipt_number varchar(20) NULL,
	first_prem_payment_mode policy_issue."payment_method_enum" NULL,
	first_prem_frequency policy_issue."premium_frequency_enum" NULL,
	short_excess_premium numeric(10, 2) NULL,
	additional_preimum_amount numeric(10, 2) NULL,
	additional_premium_paid_date timestamp NULL,
	first_premium_paid_office int8 NULL,
	additional_premium_paid_office int8 NULL,
	additional_premium_collected_by int8 NULL,
	created_by int8 NULL,
	created_at timestamp NULL,
	first_premium_collected_by int8 NULL,
	CONSTRAINT proposal_first_premium_details_proposal_id_key UNIQUE (proposal_id),
	CONSTRAINT proposal_first_premium_details_unique UNIQUE (first_prem_id),
	CONSTRAINT proposal_first_premium_details_proposal_indexing_fk FOREIGN KEY (proposal_id) REFERENCES policy_issue.proposal_indexing(proposal_id)
);


-- policy_issue.v_proposal_missing_docs_summary source

CREATE OR REPLACE VIEW policy_issue.v_proposal_missing_docs_summary
AS SELECT p.proposal_id,
    p.proposal_number,
    p.status,
    count(*) AS total_missing_docs,
    count(*) FILTER (WHERE md.status = 'PENDING'::policy_issue.missing_document_status_enum) AS pending_docs,
    count(*) FILTER (WHERE md.status = 'UPLOADED'::policy_issue.missing_document_status_enum) AS uploaded_docs,
    count(*) FILTER (WHERE md.status = 'WAIVED'::policy_issue.missing_document_status_enum) AS waived_docs,
    max(md.noted_at) AS last_noted_at
   FROM policy_issue.proposals p
     JOIN policy_issue.proposal_missing_documents md ON p.proposal_id = md.proposal_id
  WHERE p.deleted_at IS NULL
  GROUP BY p.proposal_id, p.proposal_number, p.status;

COMMENT ON VIEW policy_issue.v_proposal_missing_docs_summary IS 'Summary of missing documents per proposal';



-- DROP FUNCTION policy_issue.gin_extract_query_trgm(text, internal, int2, internal, internal, internal, internal);

CREATE OR REPLACE FUNCTION policy_issue.gin_extract_query_trgm(text, internal, smallint, internal, internal, internal, internal)
 RETURNS internal
 LANGUAGE c
 IMMUTABLE PARALLEL SAFE STRICT
AS '$libdir/pg_trgm', $function$gin_extract_query_trgm$function$
;

-- DROP FUNCTION policy_issue.gin_extract_value_trgm(text, internal);

CREATE OR REPLACE FUNCTION policy_issue.gin_extract_value_trgm(text, internal)
 RETURNS internal
 LANGUAGE c
 IMMUTABLE PARALLEL SAFE STRICT
AS '$libdir/pg_trgm', $function$gin_extract_value_trgm$function$
;

-- DROP FUNCTION policy_issue.gin_trgm_consistent(internal, int2, text, int4, internal, internal, internal, internal);

CREATE OR REPLACE FUNCTION policy_issue.gin_trgm_consistent(internal, smallint, text, integer, internal, internal, internal, internal)
 RETURNS boolean
 LANGUAGE c
 IMMUTABLE PARALLEL SAFE STRICT
AS '$libdir/pg_trgm', $function$gin_trgm_consistent$function$
;

-- DROP FUNCTION policy_issue.gin_trgm_triconsistent(internal, int2, text, int4, internal, internal, internal);

CREATE OR REPLACE FUNCTION policy_issue.gin_trgm_triconsistent(internal, smallint, text, integer, internal, internal, internal)
 RETURNS "char"
 LANGUAGE c
 IMMUTABLE PARALLEL SAFE STRICT
AS '$libdir/pg_trgm', $function$gin_trgm_triconsistent$function$
;

-- DROP FUNCTION policy_issue.gtrgm_compress(internal);

CREATE OR REPLACE FUNCTION policy_issue.gtrgm_compress(internal)
 RETURNS internal
 LANGUAGE c
 IMMUTABLE PARALLEL SAFE STRICT
AS '$libdir/pg_trgm', $function$gtrgm_compress$function$
;

-- DROP FUNCTION policy_issue.gtrgm_consistent(internal, text, int2, oid, internal);

CREATE OR REPLACE FUNCTION policy_issue.gtrgm_consistent(internal, text, smallint, oid, internal)
 RETURNS boolean
 LANGUAGE c
 IMMUTABLE PARALLEL SAFE STRICT
AS '$libdir/pg_trgm', $function$gtrgm_consistent$function$
;

-- DROP FUNCTION policy_issue.gtrgm_decompress(internal);

CREATE OR REPLACE FUNCTION policy_issue.gtrgm_decompress(internal)
 RETURNS internal
 LANGUAGE c
 IMMUTABLE PARALLEL SAFE STRICT
AS '$libdir/pg_trgm', $function$gtrgm_decompress$function$
;

-- DROP FUNCTION policy_issue.gtrgm_distance(internal, text, int2, oid, internal);

CREATE OR REPLACE FUNCTION policy_issue.gtrgm_distance(internal, text, smallint, oid, internal)
 RETURNS double precision
 LANGUAGE c
 IMMUTABLE PARALLEL SAFE STRICT
AS '$libdir/pg_trgm', $function$gtrgm_distance$function$
;

-- DROP FUNCTION policy_issue.gtrgm_in(cstring);

CREATE OR REPLACE FUNCTION policy_issue.gtrgm_in(cstring)
 RETURNS policy_issue.gtrgm
 LANGUAGE c
 IMMUTABLE PARALLEL SAFE STRICT
AS '$libdir/pg_trgm', $function$gtrgm_in$function$
;

-- DROP FUNCTION policy_issue.gtrgm_options(internal);

CREATE OR REPLACE FUNCTION policy_issue.gtrgm_options(internal)
 RETURNS void
 LANGUAGE c
 IMMUTABLE PARALLEL SAFE
AS '$libdir/pg_trgm', $function$gtrgm_options$function$
;

-- DROP FUNCTION policy_issue.gtrgm_out(policy_issue.gtrgm);

CREATE OR REPLACE FUNCTION policy_issue.gtrgm_out(policy_issue.gtrgm)
 RETURNS cstring
 LANGUAGE c
 IMMUTABLE PARALLEL SAFE STRICT
AS '$libdir/pg_trgm', $function$gtrgm_out$function$
;

-- DROP FUNCTION policy_issue.gtrgm_penalty(internal, internal, internal);

CREATE OR REPLACE FUNCTION policy_issue.gtrgm_penalty(internal, internal, internal)
 RETURNS internal
 LANGUAGE c
 IMMUTABLE PARALLEL SAFE STRICT
AS '$libdir/pg_trgm', $function$gtrgm_penalty$function$
;

-- DROP FUNCTION policy_issue.gtrgm_picksplit(internal, internal);

CREATE OR REPLACE FUNCTION policy_issue.gtrgm_picksplit(internal, internal)
 RETURNS internal
 LANGUAGE c
 IMMUTABLE PARALLEL SAFE STRICT
AS '$libdir/pg_trgm', $function$gtrgm_picksplit$function$
;

-- DROP FUNCTION policy_issue.gtrgm_same(policy_issue.gtrgm, policy_issue.gtrgm, internal);

CREATE OR REPLACE FUNCTION policy_issue.gtrgm_same(policy_issue.gtrgm, policy_issue.gtrgm, internal)
 RETURNS internal
 LANGUAGE c
 IMMUTABLE PARALLEL SAFE STRICT
AS '$libdir/pg_trgm', $function$gtrgm_same$function$
;

-- DROP FUNCTION policy_issue.gtrgm_union(internal, internal);

CREATE OR REPLACE FUNCTION policy_issue.gtrgm_union(internal, internal)
 RETURNS policy_issue.gtrgm
 LANGUAGE c
 IMMUTABLE PARALLEL SAFE STRICT
AS '$libdir/pg_trgm', $function$gtrgm_union$function$
;

-- DROP FUNCTION policy_issue.set_limit(float4);

CREATE OR REPLACE FUNCTION policy_issue.set_limit(real)
 RETURNS real
 LANGUAGE c
 STRICT
AS '$libdir/pg_trgm', $function$set_limit$function$
;

-- DROP FUNCTION policy_issue.show_limit();

CREATE OR REPLACE FUNCTION policy_issue.show_limit()
 RETURNS real
 LANGUAGE c
 STABLE PARALLEL SAFE STRICT
AS '$libdir/pg_trgm', $function$show_limit$function$
;

-- DROP FUNCTION policy_issue.show_trgm(text);

CREATE OR REPLACE FUNCTION policy_issue.show_trgm(text)
 RETURNS text[]
 LANGUAGE c
 IMMUTABLE PARALLEL SAFE STRICT
AS '$libdir/pg_trgm', $function$show_trgm$function$
;

-- DROP FUNCTION policy_issue.similarity(text, text);

CREATE OR REPLACE FUNCTION policy_issue.similarity(text, text)
 RETURNS real
 LANGUAGE c
 IMMUTABLE PARALLEL SAFE STRICT
AS '$libdir/pg_trgm', $function$similarity$function$
;

-- DROP FUNCTION policy_issue.similarity_dist(text, text);

CREATE OR REPLACE FUNCTION policy_issue.similarity_dist(text, text)
 RETURNS real
 LANGUAGE c
 IMMUTABLE PARALLEL SAFE STRICT
AS '$libdir/pg_trgm', $function$similarity_dist$function$
;

-- DROP FUNCTION policy_issue.similarity_op(text, text);

CREATE OR REPLACE FUNCTION policy_issue.similarity_op(text, text)
 RETURNS boolean
 LANGUAGE c
 STABLE PARALLEL SAFE STRICT
AS '$libdir/pg_trgm', $function$similarity_op$function$
;

-- DROP FUNCTION policy_issue.strict_word_similarity(text, text);

CREATE OR REPLACE FUNCTION policy_issue.strict_word_similarity(text, text)
 RETURNS real
 LANGUAGE c
 IMMUTABLE PARALLEL SAFE STRICT
AS '$libdir/pg_trgm', $function$strict_word_similarity$function$
;

-- DROP FUNCTION policy_issue.strict_word_similarity_commutator_op(text, text);

CREATE OR REPLACE FUNCTION policy_issue.strict_word_similarity_commutator_op(text, text)
 RETURNS boolean
 LANGUAGE c
 STABLE PARALLEL SAFE STRICT
AS '$libdir/pg_trgm', $function$strict_word_similarity_commutator_op$function$
;

-- DROP FUNCTION policy_issue.strict_word_similarity_dist_commutator_op(text, text);

CREATE OR REPLACE FUNCTION policy_issue.strict_word_similarity_dist_commutator_op(text, text)
 RETURNS real
 LANGUAGE c
 IMMUTABLE PARALLEL SAFE STRICT
AS '$libdir/pg_trgm', $function$strict_word_similarity_dist_commutator_op$function$
;

-- DROP FUNCTION policy_issue.strict_word_similarity_dist_op(text, text);

CREATE OR REPLACE FUNCTION policy_issue.strict_word_similarity_dist_op(text, text)
 RETURNS real
 LANGUAGE c
 IMMUTABLE PARALLEL SAFE STRICT
AS '$libdir/pg_trgm', $function$strict_word_similarity_dist_op$function$
;

-- DROP FUNCTION policy_issue.strict_word_similarity_op(text, text);

CREATE OR REPLACE FUNCTION policy_issue.strict_word_similarity_op(text, text)
 RETURNS boolean
 LANGUAGE c
 STABLE PARALLEL SAFE STRICT
AS '$libdir/pg_trgm', $function$strict_word_similarity_op$function$
;

-- DROP FUNCTION policy_issue.update_current_stage();

CREATE OR REPLACE FUNCTION policy_issue.update_current_stage()
 RETURNS trigger
 LANGUAGE plpgsql
AS $function$
BEGIN
    NEW.current_stage := CASE
        WHEN NEW.status IN ('DRAFT', 'INDEXED') THEN 'INDEXING'
        WHEN NEW.status IN ('DATA_ENTRY', 'QC_RETURNED', 'QC_MISSING_DOCUMENTS', 'APPROVAL_RETURNED', 'APPROVAL_MISSING_DOCUMENTS') THEN 'DATA_ENTRY'
        WHEN NEW.status IN ('QC_PENDING', 'QC_APPROVED', 'QC_REJECTED') THEN 'QC_REVIEW'
        WHEN NEW.status IN ('PENDING_MEDICAL', 'MEDICAL_APPROVED', 'MEDICAL_REJECTED') THEN 'MEDICAL'
        WHEN NEW.status IN ('APPROVAL_PENDING', 'APPROVED', 'REJECTED') THEN 'APPROVAL'
        WHEN NEW.status IN ('ISSUED', 'DISPATCHED', 'FREE_LOOK_ACTIVE', 'ACTIVE', 'FLC_CANCELLED') THEN 'ISSUANCE'
        ELSE 'INDEXING'
    END;
    RETURN NEW;
END;
$function$
;

-- DROP FUNCTION policy_issue.update_updated_at_column();

CREATE OR REPLACE FUNCTION policy_issue.update_updated_at_column()
 RETURNS trigger
 LANGUAGE plpgsql
AS $function$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$function$
;

-- DROP FUNCTION policy_issue.validate_workflow_transition();

CREATE OR REPLACE FUNCTION policy_issue.validate_workflow_transition()
 RETURNS trigger
 LANGUAGE plpgsql
AS $function$
BEGIN
    IF TG_OP = 'UPDATE' AND OLD.status IS DISTINCT FROM NEW.status THEN
        IF NOT (
            (OLD.status = 'DRAFT' AND NEW.status IN ('INDEXED', 'CANCELLED_DEATH')) OR
            (OLD.status = 'INDEXED' AND NEW.status = 'DATA_ENTRY') OR
            (OLD.status = 'DATA_ENTRY' AND NEW.status IN ('QC_PENDING', 'DATA_ENTRY')) OR
            (OLD.status = 'QC_PENDING' AND NEW.status IN ('QC_APPROVED', 'QC_REJECTED', 'QC_RETURNED', 'QC_MISSING_DOCUMENTS')) OR
            (OLD.status = 'QC_RETURNED' AND NEW.status = 'DATA_ENTRY') OR
            (OLD.status = 'QC_MISSING_DOCUMENTS' AND NEW.status = 'DATA_ENTRY') OR
            (OLD.status = 'QC_APPROVED' AND NEW.status IN ('PENDING_MEDICAL', 'APPROVAL_PENDING')) OR
            (OLD.status = 'PENDING_MEDICAL' AND NEW.status IN ('MEDICAL_APPROVED', 'MEDICAL_REJECTED')) OR
            (OLD.status = 'MEDICAL_APPROVED' AND NEW.status = 'APPROVAL_PENDING') OR
            (OLD.status = 'APPROVAL_PENDING' AND NEW.status IN ('APPROVED', 'REJECTED', 'APPROVAL_RETURNED', 'APPROVAL_MISSING_DOCUMENTS')) OR
            (OLD.status = 'APPROVAL_RETURNED' AND NEW.status = 'DATA_ENTRY') OR
            (OLD.status = 'APPROVAL_MISSING_DOCUMENTS' AND NEW.status = 'DATA_ENTRY') OR
            (OLD.status = 'APPROVED' AND NEW.status = 'ISSUED') OR
            (OLD.status = 'ISSUED' AND NEW.status = 'DISPATCHED') OR
            (OLD.status = 'DISPATCHED' AND NEW.status = 'FREE_LOOK_ACTIVE') OR
            (OLD.status = 'FREE_LOOK_ACTIVE' AND NEW.status IN ('ACTIVE', 'FLC_CANCELLED')) OR
            (OLD.status IN ('QC_REJECTED', 'MEDICAL_REJECTED') AND NEW.status = 'REJECTED')
        ) THEN
            RAISE EXCEPTION 'Invalid status transition from % to %. BR-POL-015', OLD.status, NEW.status;
        END IF;
    END IF;
    RETURN NEW;
END;
$function$
;

-- DROP FUNCTION policy_issue.word_similarity(text, text);

CREATE OR REPLACE FUNCTION policy_issue.word_similarity(text, text)
 RETURNS real
 LANGUAGE c
 IMMUTABLE PARALLEL SAFE STRICT
AS '$libdir/pg_trgm', $function$word_similarity$function$
;

-- DROP FUNCTION policy_issue.word_similarity_commutator_op(text, text);

CREATE OR REPLACE FUNCTION policy_issue.word_similarity_commutator_op(text, text)
 RETURNS boolean
 LANGUAGE c
 STABLE PARALLEL SAFE STRICT
AS '$libdir/pg_trgm', $function$word_similarity_commutator_op$function$
;

-- DROP FUNCTION policy_issue.word_similarity_dist_commutator_op(text, text);

CREATE OR REPLACE FUNCTION policy_issue.word_similarity_dist_commutator_op(text, text)
 RETURNS real
 LANGUAGE c
 IMMUTABLE PARALLEL SAFE STRICT
AS '$libdir/pg_trgm', $function$word_similarity_dist_commutator_op$function$
;

-- DROP FUNCTION policy_issue.word_similarity_dist_op(text, text);

CREATE OR REPLACE FUNCTION policy_issue.word_similarity_dist_op(text, text)
 RETURNS real
 LANGUAGE c
 IMMUTABLE PARALLEL SAFE STRICT
AS '$libdir/pg_trgm', $function$word_similarity_dist_op$function$
;

-- DROP FUNCTION policy_issue.word_similarity_op(text, text);

CREATE OR REPLACE FUNCTION policy_issue.word_similarity_op(text, text)
 RETURNS boolean
 LANGUAGE c
 STABLE PARALLEL SAFE STRICT
AS '$libdir/pg_trgm', $function$word_similarity_op$function$
;

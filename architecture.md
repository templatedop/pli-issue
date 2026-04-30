# API Architecture and Data Flow

This document maps each HTTP endpoint to:

- the request model and important incoming fields
- the main handler/repository flow
- the database tables read
- the database tables written
- external systems involved, if any

Scope:

- Based on the current `handler/*` and `repo/postgres/*` implementation
- Focused on data flow, especially request-to-table mapping
- "No local DB write" means the endpoint validates, calculates, queries, or delegates work to Temporal/external workflows without directly writing local policy tables

## Core Local Tables

These tables appear repeatedly in endpoint flows:

- `policy_issue.proposals`
- `policy_issue.proposal_indexing`
- `policy_issue.proposal_status_history`
- `policy_issue.proposal_data_entry`
- `policy_issue.proposal_insured`
- `policy_issue.proposal_nominee`
- `policy_issue.proposal_agent`
- `policy_issue.proposal_medical_info`
- `policy_issue.proposal_qc_review`
- `policy_issue.proposal_approval`
- `policy_issue.proposal_issuance`
- `policy_issue.proposal_document_ref`
- `policy_issue.proposal_missing_documents`
- `policy_issue.proposal_audit_log`
- `aadhaar_sessions`
- `bulk_upload_batch`
- `policy_issue.quote`
- `policy_issue.premium_rate_master`
- `policy_issue.rebate_master`
- `policy_issue.ys_average_age`

## Proposal APIs

| Endpoint | Request model and important fields | Main flow | Tables read | Tables written |
|---|---|---|---|---|
| `POST /v1/proposals/indexing` | `ProposalIndexingRequest`: policy/product/channel, insurant name, issue office fields, dates, quote ref, SA/term/PCA/frequency, premium amounts, `created_by` | Validates dates and product coverage fields, creates proposal number, inserts proposal, indexing, and initial status history | `policy_issue.policy_issue_seq` | `policy_issue.proposals`, `policy_issue.proposal_indexing`, `policy_issue.proposal_status_history` |
| `GET /v1/proposals/:proposal_id` | `ProposalIDUri` | Fetches proposal header/details | `policy_issue.proposals` | none |
| `GET /v1/proposals/resolve/:proposal_number` | `ProposalNumberUri` | Resolves proposal number to proposal id | `policy_issue.proposals` | none |
| `POST /v1/proposals/:proposal_id/first-premium` | `FirstPremiumRequest`: payment method, amount, receipt number, payment date, payment reference, collected_by | Validates proposal stage, records first premium, marks premium section complete | `policy_issue.proposals` | `policy_issue.proposal_indexing`, `policy_issue.proposal_data_entry` |
| `PUT /v1/proposals/:proposal_id/sections/insured` | `InsuredDetailsRequest`: `customer_id`, personal details, DOB, address, contact, `data_entry_by` | Validates proposal stage, upserts insured row, links customer on proposal, updates insured completion flag | `policy_issue.proposals` | `policy_issue.proposal_insured`, `policy_issue.proposals`, `policy_issue.proposal_data_entry` |
| `PUT /v1/proposals/:proposal_id/sections/nominees` | `NomineesRequest`: array of nominees with `nominee_id`, name, DOB, gender, relationship, share, minor/appointee, `nominee_customer_id` | Validates max 3 nominees, share total, minor rules; updates nominee row by `nominee_id`, else by `nominee_customer_id`, else inserts; duplicate create without stable key is rejected; returns saved `nominee_id` values | `policy_issue.proposals`, `policy_issue.proposal_nominee` | `policy_issue.proposal_nominee`, `policy_issue.proposal_data_entry` |
| `PUT /v1/proposals/:proposal_id/sections/policy-details` | `PolicyDetailsRequest`: SA, term/PCA, premium frequency, subsequent payment mode, policy taken under, age proof type, HUF/MWPA payloads | Validates proposal stage and coverage settings, updates proposal financial fields, updates data-entry policy fields, inserts HUF members or MWPA trustee when applicable, marks policy section complete | `policy_issue.proposals`, `policy_issue.proposal_insured`, `policy_issue.proposal_indexing` | `policy_issue.proposals`, `policy_issue.proposal_data_entry` |
| `PUT /v1/proposals/:proposal_id/sections/agent` | `AgentDetailsRequest`: agent id, salutation, name, mobile/email/landline/std code, receives correspondence, opportunity id | Validates proposal stage, upserts agent row, marks agent section complete | `policy_issue.proposals` | `policy_issue.proposal_agent`, `policy_issue.proposal_data_entry` |
| `PUT /v1/proposals/:proposal_id/sections/medical` | `MedicalInfoRequest`: array of `MedicalInfoDTO` values including insured index, disease booleans, leave/hospitalization details, family/doctor data | Validates proposal stage, upserts one medical row per insured index, marks medical section complete | `policy_issue.proposals` | `policy_issue.proposal_medical_info`, `policy_issue.proposal_data_entry` |
| `PUT /v1/proposals/:proposal_id/sections/declaration` | `DeclarationRequest`: `is_agreed` | Validates proposal stage and agreement flag, marks declaration complete | `policy_issue.proposals` | `policy_issue.proposal_data_entry` |
| `PUT /v1/proposals/:proposal_id/sections/proposer` | `ProposerDetailsRequest`: same-as-insured flag, customer id, relationship, relationship details, data entry by | Validates stage; if same as insured, copies insured customer; otherwise saves proposer using supplied `customer_id` and relationship, updates `proposer_customer_id`, marks proposer section complete | `policy_issue.proposals` | `policy_issue.proposal_proposer` logic via repo, `policy_issue.proposals`, `policy_issue.proposal_data_entry` |
| `PUT /v1/proposals/:proposal_id/submit-for-qc` | `SubmitForQCRequest`: `data_entry_by` | Validates stage, section completeness, premium paid, missing documents; updates data-entry status, updates proposal status to `QC_PENDING`, starts/signals Temporal workflow, stores workflow id | `policy_issue.proposals`, `policy_issue.proposal_data_entry`, `policy_issue.proposal_indexing`, `policy_issue.proposal_missing_documents`, `policy_issue.proposal_insured` | `policy_issue.proposal_data_entry`, `policy_issue.proposals`, `policy_issue.proposal_status_history` |
| `POST /v1/proposals/:proposal_id/start-data-entry` | `StartDataEntryRequest`: assigned_to, comments | Validates stage, moves proposal to `DATA_ENTRY`, records assignment | `policy_issue.proposals` | `policy_issue.proposals`, `policy_issue.proposal_status_history`, `policy_issue.proposal_data_entry` |
| `GET /v1/proposals/:proposal_id/summary` | `ProposalIDUri` | Fetches summary header | `policy_issue.proposals` | none |
| `GET /v1/proposals/queue` | `GetProposalQueueRequest`: status, page, limit | Fetches paginated proposals by status | `policy_issue.proposals` | none |
| `GET /v1/proposals/sections` | `GetProposalSectionRequest`: section, proposal_number or quote_ref_number | Resolves proposal, then fetches section-specific data | section-dependent: `policy_issue.proposals`, `policy_issue.proposal_indexing`, `policy_issue.proposal_insured`, `policy_issue.proposal_nominee`, `policy_issue.proposal_agent`, `policy_issue.proposal_medical_info`, `policy_issue.proposal_qc_review`, `policy_issue.proposal_approval`, `policy_issue.proposal_data_entry` | none |
| `GET /v1/proposals/:proposal_id/audit-logs` | `ProposalIDUri` | Fetches proposal-level audit logs | `policy_issue.proposal_audit_log` | none |
| `GET /v1/proposals/:proposal_id/entities/:entity_type/:entity_id/audit-logs` | entity path params | Fetches entity-scoped audit logs | `policy_issue.proposal_audit_log` | none |

### `/proposals/sections` section-to-table map

- `indexing` -> `policy_issue.proposal_indexing`
- `insured` -> `policy_issue.proposal_insured`
- `nominee` -> `policy_issue.proposal_nominee`
- `agent` -> `policy_issue.proposal_agent`
- `medical` -> `policy_issue.proposal_medical_info`
- `qc-review` -> `policy_issue.proposal_qc_review`
- `approval` -> `policy_issue.proposal_approval`
- `data-entry` / summary completion flags -> `policy_issue.proposal_data_entry`

## Approval APIs

| Endpoint | Request model and important fields | Main flow | Tables read | Tables written |
|---|---|---|---|---|
| `POST /v1/proposals/:proposal_id/qc-decision` | `QCDecisionRequest`: decision, reviewer_id, comments, optional acceptance date, missing docs array | Validates proposal in `QC_PENDING`, optionally creates missing-document rows, upserts QC review and acceptance date, signals workflow | `policy_issue.proposals` | `policy_issue.proposal_qc_review`, `policy_issue.proposals`, `policy_issue.proposal_missing_documents` |
| `POST /v1/proposals/:proposal_id/approver-decision` | `ApproverDecisionRequest`: decision, approver_id, comments, missing docs array | Validates proposal in `APPROVAL_PENDING`, writes approval record, optional missing-doc rows, signals workflow | `policy_issue.proposals` | `policy_issue.proposal_approval`, `policy_issue.proposal_missing_documents` |
| `POST /v1/proposals/:proposal_id/qr-approve` | `QRApproveRequest`: reviewer_id, comments, optional acceptance date | Validates stage, records QC approval, signals workflow | `policy_issue.proposals` | `policy_issue.proposal_qc_review` |
| `POST /v1/proposals/:proposal_id/qr-reject` | `QRRejectRequest`: reviewer_id, comments | Validates stage, records QC rejection, signals workflow | `policy_issue.proposals` | `policy_issue.proposal_qc_review` |
| `POST /v1/proposals/:proposal_id/qr-return` | `QRReturnRequest`: reviewer_id, comments | Validates stage, records QC return, signals workflow | `policy_issue.proposals` | `policy_issue.proposal_qc_review` |
| `POST /v1/proposals/:proposal_id/approve` | `ApproverApproveRequest`: approver_id, comments | Validates stage, records approval, signals workflow | `policy_issue.proposals` | `policy_issue.proposal_approval` |
| `POST /v1/proposals/:proposal_id/reject` | `ApproverRejectRequest`: approver_id, comments | Validates stage, records rejection, signals workflow | `policy_issue.proposals` | `policy_issue.proposal_approval` |
| `POST /v1/proposals/:proposal_id/qc-missing-documents` | `QCMissingDocumentsRequest`: reviewer_id, comments, documents[] | Creates missing document rows for QC stage and updates workflow via QC decision path | `policy_issue.proposals` | `policy_issue.proposal_missing_documents`, `policy_issue.proposal_qc_review` |

## Quote APIs

| Endpoint | Request model and important fields | Main flow | Tables read | Tables written |
|---|---|---|---|---|
| `GET /v1/products` | `GetProductsRequest`: policy type, is_active | Fetches product list for quote API | product master tables | none |
| `POST /v1/quotes/calculate/:product_code` | `QuoteCalculateRequest`: DOB, calculation date, gender, periodicity, term/PCA, SA, child/spouse DOB | Calculates age, fetches product and premium rate, applies rebate/GST/loading logic | `policy_issue.premium_rate_master`, `policy_issue.rebate_master`, `policy_issue.ys_average_age`, product master | none |
| `POST /v1/quotes` | `QuoteCreateRequest`: calculation id, proposer object, coverage object, premium object, channel, created_by | Persists saved quote record after calculation | `policy_issue.policy_issue_seq` | `policy_issue.quote` |
| `GET /v1/quotes/:quote_id` | `GetQuoteRequestParams` | Fetches quote by id | `policy_issue.quote` | none |
| `POST /v1/quotes/:quote_ref_number/convert-to-proposal` | `QuoteConvertRequest`: quote_ref_number, customer_id, created_by | Reads quote, checks duplicate conversion, creates proposal/indexing from quote path, updates quote status to converted | `policy_issue.quote`, `policy_issue.proposals` | `policy_issue.proposals`, `policy_issue.proposal_indexing`, `policy_issue.proposal_status_history`, `policy_issue.quote` |
| `POST /v1/quotes/generate-quote/:product_code` | `QuoteGenerateRequest`: product, proposer, periodicity, term/PCA, SA, policy type/channel, created_by | Runs calculation plus quote generation flow, may persist quote and PDF metadata depending on implementation path | product and quote lookup tables | usually `policy_issue.quote` |
| `GET /v1/quotes/ref/:quote_ref_number` | `GetQuoteRefRequestParams` | Fetches quote by reference number | `policy_issue.quote` | none |

## Policy APIs

| Endpoint | Request model and important fields | Main flow | Tables read | Tables written |
|---|---|---|---|---|
| `GET /v1/policies/:policy_id` | `PolicyIDUri` | Retrieves policy/proposal detail for issued policy lifecycle | `policy_issue.proposals`, `policy_issue.proposal_issuance` | none |
| `POST /v1/policies/:policy_id/flc-cancel` | `FLCCancelRequest`: reason, requested_by, request_date | Validates policy status and issuance window, computes refund, records FLC cancellation, updates proposal status | `policy_issue.proposals`, `policy_issue.proposal_issuance`, `policy_issue.proposal_indexing` | `policy_issue.proposal_issuance`, `policy_issue.proposals`, `policy_issue.proposal_status_history` |
| `GET /v1/policies/:policy_id/flc-status` | `PolicyIDUri` | Reads proposal status and issuance info to compute FLC eligibility window/status | `policy_issue.proposals`, `policy_issue.proposal_issuance` | none |

## FLC Management APIs

These are proposal-oriented FLC endpoints. They are distinct from `/policies/:policy_id/flc-*`.

| Endpoint | Request model and important fields | Main flow | Tables read | Tables written |
|---|---|---|---|---|
| `POST /v1/proposals/:proposal_id/initiate-flc` | `FLCInitiateRequest`: customer_id, request_reason, comments | Records FLC request metadata | none required before write in current code | `policy_issue.proposal_issuance` and/or proposal FLC fields through repo method |
| `POST /v1/proposals/:proposal_id/approve-flc` | `FLCApproveRequest`: approver_id, comments | Updates proposal status to `FLC_CANCELLED` | `policy_issue.proposals` | `policy_issue.proposals`, `policy_issue.proposal_status_history` |
| `POST /v1/proposals/:proposal_id/reject-flc` | `FLCRejectRequest`: approver_id, reject_reason, comments | Updates proposal status back to `ACTIVE` | `policy_issue.proposals` | `policy_issue.proposals`, `policy_issue.proposal_status_history` |
| `GET /v1/proposals/:proposal_id/flc-status` | `FLCStatusUri` | Returns proposal status only | `policy_issue.proposals` | none |
| `GET /v1/proposals/flc-queue` | `FLCQueueRequest`: status, pagination | Returns placeholder queue response in current implementation | none | none |

## Document APIs

| Endpoint | Request model and important fields | Main flow | Tables read | Tables written |
|---|---|---|---|---|
| `GET /v1/proposals/:proposal_id/required-documents` | `ProposalIDUri` | Reads proposal + product + existing docs; computes dynamic checklist | `policy_issue.proposals`, `policy_issue.proposal_document_ref`, product master | none |
| `POST /v1/proposals/:proposal_id/documents` | `DocumentUploadRequest`: document_type, file_name, mime_type, size, document_date, comments, uploaded_by | Validates proposal and file metadata, creates document reference row | `policy_issue.proposals` | `policy_issue.proposal_document_ref` |
| `GET /v1/proposals/:proposal_id/documents/:document_id` | `DocumentIDUri` | Fetches document reference for download metadata | `policy_issue.proposal_document_ref` | none |
| `DELETE /v1/proposals/:proposal_id/documents/:document_id` | `DocumentIDUri` | Removes/deactivates document reference | `policy_issue.proposal_document_ref` | `policy_issue.proposal_document_ref` |
| `GET /v1/proposals/:proposal_id/missing-documents` | `MissingDocumentsQuery` | Lists missing documents by stage/status | `policy_issue.proposal_missing_documents` | none |
| `POST /v1/proposals/:proposal_id/missing-documents` | `MissingDocumentCreateRequest`: document type, description, reason, stage, notes, noted_by | Creates missing-document row | none required before write in current code | `policy_issue.proposal_missing_documents` |
| `PUT /v1/proposals/:proposal_id/missing-documents/:missing_doc_id/resolve` | `MissingDocumentResolveRequest`: status, uploaded document id, waiver reason, resolution notes, resolved_by | Resolves missing document as uploaded or waived | `policy_issue.proposal_missing_documents` | `policy_issue.proposal_missing_documents` |

## Aadhaar APIs

| Endpoint | Request model and important fields | Main flow | Tables read | Tables written |
|---|---|---|---|---|
| `POST /v1/proposals/aadhaar/initiate` | `AadhaarInitiateRequest`: aadhaar number, purpose | Generates session + transaction ids and stores OTP session | none | `aadhaar_sessions` |
| `POST /v1/proposals/aadhaar/verify-otp` | `AadhaarVerifyOTPRequest`: transaction_id, otp | Looks up session, marks OTP verified, stores mock UIDAI data | `aadhaar_sessions` | `aadhaar_sessions` |
| `POST /v1/proposals/aadhaar/submit` | `AadhaarSubmitRequest`: session id, policy/product, SA, term/PCA, frequency, channel, contact, premium flags, salutation | Reads verified session and product; creates Aadhaar-based proposal, insured, data-entry, indexing, status history; may start workflow | `aadhaar_sessions`, product master | `policy_issue.proposals`, `policy_issue.proposal_indexing`, `policy_issue.proposal_insured`, `policy_issue.proposal_data_entry`, `policy_issue.proposal_status_history` |

## Bulk Upload APIs

| Endpoint | Request model and important fields | Main flow | Tables read | Tables written |
|---|---|---|---|---|
| `POST /v1/bulk-upload/proposals` | `BulkUploadRequest`: file metadata, total_rows, payment_type, cheque_amount, uploaded_by | Validates file constraints, creates batch row, starts Temporal bulk workflow | none | `bulk_upload_batch` |
| `GET /v1/bulk-upload/batches/:batch_id` | `BatchIDUri` | Reads batch row and proposal numbers associated with indexing batch id | `bulk_upload_batch`, `proposals`, `proposal_indexing` | none |

## Customer APIs

These endpoints are workflow-driven and primarily integrate with external customer management flows. They do not directly write local policy tables in the current handler code.

| Endpoint | Request model and important fields | Main flow | Local tables read | Local tables written |
|---|---|---|---|---|
| `POST /v1/customer/get` | `CustomerGetInput`: lookup type, customer id/number, include_sections | Starts `CustomerGetWorkflow` and returns workflow result | none | none |
| `POST /v1/customer/create` | `CustomerCreateInput`: identity, addresses, contacts, employment, bank accounts, additional info, preferences | Starts `CustomerCreateWorkflowSplit` | none | none |
| `POST /v1/customer/deduplication-check` | `DedupInput`: name, DOB, Aadhaar/PAN masked values | Starts `CustomerDeduplicationWorkflow` | none | none |
| `POST /v1/customer/address` | `CustomerAddressInput`: action, customer id, address payload | Starts `CustomerAddressWorkflow` | none | none |
| `POST /v1/customer/contact` | `CustomerContactInput`: action, customer id, contacts payload | Starts customer contact workflow | none | none |

## Validation APIs

Validation endpoints do not write local tables. Some read product/proposal data.

| Endpoint | Request model and important fields | Main flow | Tables read | Tables written |
|---|---|---|---|---|
| `POST /v1/validate/eligibility` | `EligibilityCheckRequest`: product, policy type, DOB, SA, term, aggregate SA inputs | Product/age/term/SA validation | product master | none |
| `POST /v1/validate/aadhaar-format` | `AadhaarFormatRequest` | Regex validation only | none | none |
| `POST /v1/validate/pan-format` | `PANFormatRequest` | Regex validation only | none | none |
| `POST /v1/validate/pincode` | `PincodeValidationRequest` | Format and state cross-check only | none | none |
| `POST /v1/validate/bank-ifsc` | `IFSCValidationRequest` | Regex validation only | none | none |
| `POST /v1/validate/nominee-shares` | `NomineeSharesRequest` | Total share, nominee count, minor-appointee validation | none | none |
| `POST /v1/validate/date-chain` | `DateChainValidationRequest` | Declaration/receipt/indexing/proposal date ordering validation | none | none |
| `POST /v1/validate/aggregate-sa` | `AggregateSACheckRequest`: customer_id, policy type, proposed_sa | Reads existing aggregate SA from proposal side | `policy_issue.proposals` and aggregate logic path in repo | none |

## Calculation APIs

Calculation endpoints do not write local tables. They are preview APIs.

| Endpoint | Request model and important fields | Main flow | Tables read | Tables written |
|---|---|---|---|---|
| `POST /v1/calculate/premium` | `PremiumCalculationRequest`: product, DOB, calc date, gender, SA, term/PCA, periodicity, age proof, state, spouse/parent DOB | Computes ANB, fetches premium rate, rebate, GST, loading | `policy_issue.premium_rate_master`, `policy_issue.rebate_master`, `policy_issue.ys_average_age`, product master | none |
| `POST /v1/calculate/maturity-value` | `MaturityCalculationRequest`: product, SA, policy term | Reads product config and computes maturity estimate | product master | none |
| `POST /v1/calculate/flc-refund` | `FLCRefundCalculationRequest`: premium paid, days of coverage, base premium, stamp duty, medical fee | Pure formula calculation | none | none |
| `POST /v1/calculate/gst` | `GSTCalculationRequest`: base amount, insured state, provider state | Pure GST split calculation | none | none |
| `GET /v1/calculate/term-and-premium-ceasing-age/:product_code` | `GetTermOrPremiumCeasingAgeRequest`: product, DOB, calc date, spouse DOB | Reads product rate master to return allowed term/PCA values | `policy_issue.premium_rate_master`, product master | none |

## Lookup APIs

Most lookup endpoints are static in code. Product lookup reads product master.

| Endpoint | Request model | Main flow | Tables read | Tables written |
|---|---|---|---|---|
| `GET /v1/lookup/products` | none | Reads product list | product master | none |
| `GET /v1/lookup/relationships` | none | Static enum list | none | none |
| `GET /v1/lookup/salutations` | none | Static enum list | none | none |
| `GET /v1/lookup/states` | none | Static state list | none | none |
| `GET /v1/lookup/occupations` | none | Static occupation list | none | none |
| `GET /v1/lookup/age-proof-types` | none | Static lookup | none | none |
| `GET /v1/lookup/payment-modes` | none | Static lookup | none | none |
| `GET /v1/lookup/document-types` | none | Static lookup | none | none |
| `GET /v1/lookup/rejection-reasons` | none | Static lookup | none | none |
| `GET /v1/lookup/cancellation-reasons` | none | Static lookup | none | none |

## Workflow APIs

Workflow endpoints interact with Temporal, not local policy tables.

| Endpoint | Request model and important fields | Main flow | Tables read | Tables written |
|---|---|---|---|---|
| `GET /v1/workflows/:workflow_id/state` | `WorkflowIDUri` | Calls Temporal `DescribeWorkflowExecution` and workflow query handler | none | none |
| `POST /v1/workflows/:workflow_id/signal/:signal_name` | `WorkflowSignalRequest`: workflow id, signal name, payload | Sends Temporal signal to running workflow | none | none |

## Internal Temporal Flow

These are service-internal workflow/activity interactions that are not exposed as HTTP endpoints but are important for data flow.

| Internal step | Main flow | Tables read | Tables written | External systems |
|---|---|---|---|---|
| `PolicyIssuanceWorkflow` -> `CreatePolicyIssuanceActivity` | Creates issued-policy row after approval and generated policy number | `policy_issue.proposals` | `policy_issue.proposal_issuance`, `policy_issue.proposals` |
| `PolicyIssuanceWorkflow` -> `GetPolicyIssuanceActivity` | Reloads issuance dates after issuance row creation | `policy_issue.proposal_issuance` | none | none |
| `PolicyIssuanceWorkflow` -> `GetIndexingDetailsActivity` | Reads proposal header, indexing dates/location fields, and first-premium fields before building PM lifecycle request | `policy_issue.proposals`, `policy_issue.proposal_indexing` | none | none |
| `PolicyIssuanceWorkflow` -> `StartPMLifecycleActivity` | Builds PM lifecycle payload for issued policy, enriches any missing fields again from proposal/indexing tables, then sends `SignalWithStart` to PM lifecycle workflow | `policy_issue.proposals`, `policy_issue.proposal_indexing`, `policy_issue.proposal_issuance` | `policy_issue.proposal_issuance` (`pm_signal_status`, attempts, last error, PM workflow id) | Temporal PM worker via `SignalWithStartWorkflow` |

Notes for PM lifecycle handoff:

- The workflow now reads `entry_path`, `channel`, `current_stage`, `declaration_date`, `receipt_date`, `indexing_date`, `first_premium_paid`, first-premium references, and issue-office fields from `policy_issue.proposal_indexing` before creating `StartPMLifecycleInput`.
- `StartPMLifecycleActivity` also performs the same enrichment defensively so reconciliation retries can rebuild a complete PM payload even when the retry input is partial.
- `GetProposalByID` is used as the proposal-side source for PM payload fields such as proposer/payer linkage, premium mode context, and proposal metadata needed outside `proposal_indexing`.

## Status APIs

| Endpoint | Request model | Main flow | Tables read | Tables written |
|---|---|---|---|---|
| `GET /v1/proposals/:proposal_id/status` | `ProposalIDUri` | Reads current proposal status | `policy_issue.proposals` | none |
| `GET /v1/proposals/:proposal_id/timeline` | `ProposalIDUri` | Reads proposal and full status history | `policy_issue.proposals`, `policy_issue.proposal_status_history` | none |
| `GET /v1/policies/:policy_id/status` | `PolicyIDUri` | Reads proposal-as-policy status and policy number | `policy_issue.proposals`, `policy_issue.proposal_indexing`/policy number lookup path | none |

## Request-to-Table Cheatsheet

These are the most important write mappings for data-entry screens:

- `InsuredDetailsRequest` -> `policy_issue.proposal_insured`, plus `policy_issue.proposals.customer_id`, plus section flag in `policy_issue.proposal_data_entry`
- `NomineesRequest` -> `policy_issue.proposal_nominee`, plus section flag in `policy_issue.proposal_data_entry`
- `PolicyDetailsRequest` -> `policy_issue.proposals` financial fields, `policy_issue.proposal_data_entry` policy fields, optional HUF/MWPA details in data-entry-related storage path
- `AgentDetailsRequest` -> `policy_issue.proposal_agent`, plus section flag in `policy_issue.proposal_data_entry`
- `MedicalInfoRequest` -> `policy_issue.proposal_medical_info`, plus section flag in `policy_issue.proposal_data_entry`
- `DeclarationRequest` -> section flag in `policy_issue.proposal_data_entry`
- `ProposerDetailsRequest` -> proposer table path plus `policy_issue.proposals.proposer_customer_id`, plus section flag in `policy_issue.proposal_data_entry`

## Notes and Current Implementation Caveats

- Customer endpoints are workflow-driven; persistence happens in external/customer workflows rather than local policy tables.
- Several lookup endpoints are static and intentionally do not touch the database.
- `/v1/proposals/flc-queue` currently returns an empty queue placeholder.
- `ConvertQuoteToProposal` logically writes proposal/indexing/history and updates quote status even though the final write sequence is spread across quote and proposal repositories.
- `GetPolicyStatus` and `GetPolicy` treat policy lifecycle as a stage of a proposal rather than a separate top-level policy entity.
- PM lifecycle signaling is part of the internal issuance workflow, not an HTTP endpoint. Its payload is assembled from both `policy_issue.proposals` and `policy_issue.proposal_indexing`, with retry state persisted in `policy_issue.proposal_issuance`.
- This document reflects current code behavior, not a future-state design.

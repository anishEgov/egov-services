-- Create employee table
CREATE TABLE IF NOT EXISTS eg_hrms_employee (
    id BIGSERIAL NOT NULL,
    uuid VARCHAR(1024) PRIMARY KEY,
    code VARCHAR(250),
    tenantid VARCHAR(250) NOT NULL,
    employeestatus VARCHAR(250),
    employeetype VARCHAR(250),
    dateofappointment BIGINT,
    active BOOLEAN DEFAULT TRUE,
    reactivateemployee BOOLEAN DEFAULT FALSE,
    createdby VARCHAR(250) NOT NULL,
    createddate BIGINT NOT NULL,
    lastmodifiedby VARCHAR(250),
    lastmodifieddate BIGINT,
    UNIQUE (code, tenantid)
);

CREATE INDEX idx_employee_code ON eg_hrms_employee(code);
CREATE INDEX idx_employee_tenant ON eg_hrms_employee(tenantid);
CREATE INDEX idx_employee_active ON eg_hrms_employee(active);

-- Create assignment table
CREATE TABLE IF NOT EXISTS eg_hrms_assignment (
    uuid VARCHAR(1024) PRIMARY KEY,
    employeeid VARCHAR(1024) NOT NULL REFERENCES eg_hrms_employee(uuid) ON DELETE CASCADE,
    position BIGINT,
    department VARCHAR(250),
    designation VARCHAR(250),
    fromdate BIGINT,
    todate BIGINT,
    govtordernumber VARCHAR(250),
    reportingto VARCHAR(250),
    ishod BOOLEAN DEFAULT FALSE,
    iscurrentassignment BOOLEAN DEFAULT FALSE,
    tenantid VARCHAR(250) NOT NULL,
    isactive BOOLEAN DEFAULT TRUE,
    createdby VARCHAR(250) NOT NULL,
    createddate BIGINT NOT NULL,
    lastmodifiedby VARCHAR(250),
    lastmodifieddate BIGINT,
    CONSTRAINT chk_assignment_dates CHECK (fromdate IS NULL OR todate IS NULL OR fromdate <= todate)
);

CREATE INDEX idx_assignment_employee ON eg_hrms_assignment(employeeid);
CREATE INDEX idx_assignment_department ON eg_hrms_assignment(department);
CREATE INDEX idx_assignment_designation ON eg_hrms_assignment(designation);
CREATE INDEX idx_assignment_position ON eg_hrms_assignment(position);

-- Create jurisdiction table
CREATE TABLE IF NOT EXISTS eg_hrms_jurisdiction (
    uuid VARCHAR(1024) PRIMARY KEY,
    employeeid VARCHAR(1024) NOT NULL REFERENCES eg_hrms_employee(uuid) ON DELETE CASCADE,
    hierarchy VARCHAR(250) NOT NULL,
    boundarytype VARCHAR(250) NOT NULL,
    boundary VARCHAR(250) NOT NULL,
    tenantid VARCHAR(250) NOT NULL,
    isactive BOOLEAN DEFAULT TRUE,
    createdby VARCHAR(250) NOT NULL,
    createddate BIGINT NOT NULL,
    lastmodifiedby VARCHAR(250),
    lastmodifieddate BIGINT
);

CREATE INDEX idx_jurisdiction_employee ON eg_hrms_jurisdiction(employeeid);

-- Create service history table
CREATE TABLE IF NOT EXISTS eg_hrms_servicehistory (
    uuid VARCHAR(1024) PRIMARY KEY,
    employeeid VARCHAR(1024) NOT NULL REFERENCES eg_hrms_employee(uuid) ON DELETE CASCADE,
    servicestatus VARCHAR(250),
    servicefrom BIGINT,
    serviceto BIGINT,
    ordernumber VARCHAR(250),
    iscurrentposition BOOLEAN DEFAULT FALSE,
    location VARCHAR(250),
    tenantid VARCHAR(250) NOT NULL,
    createdby VARCHAR(250) NOT NULL,
    createddate BIGINT NOT NULL,
    lastmodifiedby VARCHAR(250),
    lastmodifieddate BIGINT
);

CREATE INDEX idx_servicehistory_employee ON eg_hrms_servicehistory(employeeid);

-- Create educational details table
CREATE TABLE IF NOT EXISTS eg_hrms_educationaldetails (
    uuid VARCHAR(1024) PRIMARY KEY,
    employeeid VARCHAR(1024) NOT NULL REFERENCES eg_hrms_employee(uuid) ON DELETE CASCADE,
    qualification VARCHAR(250),
    stream VARCHAR(250),
    yearofpassing BIGINT,
    university VARCHAR(250),
    remarks VARCHAR(250),
    isactive BOOLEAN DEFAULT TRUE,
    tenantid VARCHAR(250) NOT NULL,
    createdby VARCHAR(250) NOT NULL,
    createddate BIGINT NOT NULL,
    lastmodifiedby VARCHAR(250),
    lastmodifieddate BIGINT
);

CREATE INDEX idx_education_employee ON eg_hrms_educationaldetails(employeeid);

-- Create departmental tests table
CREATE TABLE IF NOT EXISTS eg_hrms_departmentaltests (
    uuid VARCHAR(1024) PRIMARY KEY,
    employeeid VARCHAR(1024) NOT NULL REFERENCES eg_hrms_employee(uuid) ON DELETE CASCADE,
    test VARCHAR(250),
    yearofpassing BIGINT,
    remarks VARCHAR(250),
    isactive BOOLEAN DEFAULT TRUE,
    tenantid VARCHAR(250) NOT NULL,
    createdby VARCHAR(250) NOT NULL,
    createddate BIGINT NOT NULL,
    lastmodifiedby VARCHAR(250),
    lastmodifieddate BIGINT
);

CREATE INDEX idx_tests_employee ON eg_hrms_departmentaltests(employeeid);

-- Create employee documents table
CREATE TABLE IF NOT EXISTS eg_hrms_empdocuments (
    uuid VARCHAR(1024) PRIMARY KEY,
    employeeid VARCHAR(1024) NOT NULL REFERENCES eg_hrms_employee(uuid) ON DELETE CASCADE,
    documentid VARCHAR(250) NOT NULL,
    documentname VARCHAR(250),
    referencetype VARCHAR(250),
    referenceid VARCHAR(250) NOT NULL,
    tenantid VARCHAR(250) NOT NULL,
    createdby VARCHAR(250) NOT NULL,
    createddate BIGINT NOT NULL,
    lastmodifiedby VARCHAR(250),
    lastmodifieddate BIGINT
);

CREATE INDEX idx_documents_employee ON eg_hrms_empdocuments(employeeid);

-- Create deactivation details table
CREATE TABLE IF NOT EXISTS eg_hrms_deactivationdetails (
    uuid VARCHAR(1024) PRIMARY KEY,
    employeeid VARCHAR(1024) NOT NULL REFERENCES eg_hrms_employee(uuid) ON DELETE CASCADE,
    reasonfordeactivation VARCHAR(250),
    effectivefrom BIGINT,
    ordernumber VARCHAR(250),
    remarks VARCHAR(250),
    tenantid VARCHAR(250) NOT NULL,
    createdby VARCHAR(250) NOT NULL,
    createddate BIGINT NOT NULL,
    lastmodifiedby VARCHAR(250),
    lastmodifieddate BIGINT
);

CREATE INDEX idx_deactivation_employee ON eg_hrms_deactivationdetails(employeeid);

-- Create reactivation details table
CREATE TABLE IF NOT EXISTS eg_hrms_reactivationdetails (
    uuid VARCHAR(1024) PRIMARY KEY,
    employeeid VARCHAR(1024) NOT NULL REFERENCES eg_hrms_employee(uuid) ON DELETE CASCADE,
    reasonforreactivation VARCHAR(250),
    effectivefrom BIGINT,
    ordernumber VARCHAR(250),
    remarks VARCHAR(250),
    tenantid VARCHAR(250) NOT NULL,
    createdby VARCHAR(250) NOT NULL,
    createddate BIGINT NOT NULL,
    lastmodifiedby VARCHAR(250),
    lastmodifieddate BIGINT
);

CREATE INDEX idx_reactivation_employee ON eg_hrms_reactivationdetails(employeeid);

-- Create sequence for position IDs
CREATE SEQUENCE IF NOT EXISTS EG_HRMS_POSITION START WITH 1 INCREMENT BY 1;

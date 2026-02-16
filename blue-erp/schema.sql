 

-- Create table for 
CREATE TABLE customers (
    id BIGINT PRIMARY KEY,
    uuid TEXT NOT NULL UNIQUE,
    name TEXT NOT NULL,
    email TEXT NOT NULL,
    phone TEXT NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP

);
-- Create table for 
CREATE TABLE invoices (
    id BIGINT PRIMARY KEY,
    invoice_number TEXT NOT NULL UNIQUE,
    customer_id BIGINT REFERENCES customers(id),
    total_amount NUMERIC(18,2) NOT NULL,
    status TEXT NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP

);
-- Create table for 
CREATE TABLE invoicelines (
    id BIGINT PRIMARY KEY,
    invoice_id BIGINT REFERENCES invoices(id),
    description TEXT NOT NULL,
    quantity INTEGER NOT NULL,
    unit_price NUMERIC(18,2) NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP

);
-- Create table for 
CREATE TABLE journalentrys (
    id BIGINT PRIMARY KEY,
    reference_number TEXT NOT NULL UNIQUE,
    invoice_id BIGINT REFERENCES invoices(id),
    document_type TEXT NOT NULL,
    status TEXT NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP

);
-- Create table for 
CREATE TABLE ledgerentrys (
    id BIGINT PRIMARY KEY,
    journal_entry_id BIGINT REFERENCES journal_entries(id),
    account_code TEXT NOT NULL,
    debit NUMERIC(18,2) DEFAULT 0,
    credit NUMERIC(18,2) DEFAULT 0,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP

);

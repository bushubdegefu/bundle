# Inventory Module Design (Enterprise-grade)

This document captures the UI/UX design, flows, and integration points for the Inventory module.

## Goals
- Support warehouse management, product catalog, stock levels, stock movement tracking
- Provide low-stock alerts, bulk actions, and cross-module links to OMS shipments
- Enterprise workflows: approvals for large adjustments, staged stock reconciliations, role-based views

## High-level pages
- Dashboard: Key KPIs, low-stock list, recent movements, quick actions
- Warehouses: List, create, edit, detail view with stocks and movements
- Products: Catalog with SKUs, snapshots, active toggle
- Stocks: Grid of product x warehouse, filters, bulk actions, reconcile flow
- Stock Movements: Activity timeline and filters (adjust, reservation, shipment)

## Lifecycle states & transitions
- Stock: Available, Reserved, Committed, OnHold
- StockMovement: Draft -> PendingApproval -> Completed -> Reversed
- Approvals: Large adjustments (> threshold) create approval requests assigned to managers

## Multi-step creation flows
- Create Warehouse: Basic info -> Configure zones -> Assign managers -> Finalize
- Stock Adjustment: Select products -> Enter quantities/reasons -> Review diff -> Submit (optimistic update) -> Approval (if needed)

## Relationship UX
- OMS shipments link to Warehouses via a "Assign to warehouse" drawer on Shipment detail. This triggers stock reservation flows.
- Product detail shows stocks across warehouses with quick-transfer and transfer workflow (source, destination, qty, confirm)

## Business validation rules
- Prevent negative available stock unless override with an approval.
- Enforce unique SKU and Warehouse name.
- When reserving stock for an order, validate available >= reservation.

## Financial calculations
- Stock value = sum(quantity * latest_unit_cost) per warehouse/product.
- When linking shipments to warehouses, show forecasted stock change and value impact.

## Role-based UI
- Warehouse Clerk: create movements, view stocks
- Inventory Manager: approve adjustments, configure warehouses
- Finance: read-only with stock valuation views

## UX patterns
- Side panels and drawers for quick actions (adjust, transfer, assign)
- Activity timeline on entity detail with filters and actor badges
- Bulk select + action toolbar for reconciling or mass adjustments
- Empty states with guided onboarding (create first warehouse/product)

## Optimistic updates
- On stock adjust and transfer, show optimistic changes and allow undo until backend confirms or rejection occurs.

## Cross-module interactions
- Link OMS shipment to warehouse: Reservation created and visible in both OMS and Inventory timelines.
- Link ERP invoices to stock movements for returns/refunds reconciliation.

## Error & empty states
- Toast with retry for API errors; inline form errors for validation failures.
- Empty lists show CTA to create first resource and link to docs.

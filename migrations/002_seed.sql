-- Development seed: demo tenant and tenant-specific admin role.
INSERT INTO tenants(name,code,status) VALUES ('Demo Organization','demo','active') ON CONFLICT(code) DO NOTHING;
INSERT INTO roles(tenant_id,name,description)
SELECT id,'Admin','Demo administrator role; assign to a registered member' FROM tenants WHERE code='demo'
ON CONFLICT(tenant_id,name) DO NOTHING;
INSERT INTO role_permissions(role_id,permission_id)
SELECT r.id,p.id FROM roles r CROSS JOIN permissions p JOIN tenants t ON t.id=r.tenant_id WHERE t.code='demo' AND r.name='Admin'
ON CONFLICT DO NOTHING;

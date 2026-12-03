-- "No custom domain" must be NULL: the unique index allows only one empty string.
UPDATE projects SET custom_domain = NULL WHERE btrim(custom_domain) = '';

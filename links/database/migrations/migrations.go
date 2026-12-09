package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000002_create_jobs_table", Run: createJobsTable},
	{Name: "2026_12_09_165641_create_links_table", Run: createLinksTable},
	{Name: "2026_12_09_165954_add_user_id_to_links_table", Run: addUserIdToLinksTable},
	{Name: "2026_12_09_171515_create_features_table", Run: createFeaturesTable},
	{Name: "2026_12_09_171518_create_workflow_tables", Run: createWorkflowTables},
}

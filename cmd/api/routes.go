package main

import (
	"expvar"
	"net/http"

	"github.com/julienschmidt/httprouter"
)

func (app *application) routes() http.Handler {
	// setup a new router
	router := httprouter.New()
	// handle 404
	router.NotFound = http.HandlerFunc(app.notFoundResponse)
	// handle 405
	router.MethodNotAllowed = http.HandlerFunc(app.methodNotAllowedResponse)
	// setup routes
	router.HandlerFunc(http.MethodGet, "/v1/healthcheck", app.healthcheckHandler)

	// -----
	// Routes for reference data (regions, formations, postings, ranks)
	router.HandlerFunc(http.MethodGet,
		"/v1/regions",
		app.requireActivatedUser(app.requirePermission("reference:read", app.listRegionsHandler)))

	router.HandlerFunc(http.MethodGet,
		"/v1/regions/:id",
		app.requireActivatedUser(app.requirePermission("reference:read", app.displayRegionHandler)))

	router.HandlerFunc(http.MethodGet,
		"/v1/formations",
		app.requireActivatedUser(app.requirePermission("reference:read", app.listFormationsHandler)))

	router.HandlerFunc(http.MethodGet,
		"/v1/formations/:id",
		app.requireActivatedUser(app.requirePermission("reference:read", app.displayFormationHandler)))

	router.HandlerFunc(http.MethodGet,
		"/v1/postings",
		app.requireActivatedUser(app.requirePermission("reference:read", app.listPostingsHandler)))

	router.HandlerFunc(http.MethodGet,
		"/v1/postings/:id",
		app.requireActivatedUser(app.requirePermission("reference:read", app.displayPostingHandler)))

	router.HandlerFunc(http.MethodGet,
		"/v1/ranks",
		app.requireActivatedUser(app.requirePermission("reference:read", app.listRanksHandler)))

	router.HandlerFunc(http.MethodGet,
		"/v1/ranks/:id",
		app.requireActivatedUser(app.requirePermission("reference:read", app.displayRankHandler)))
	// -----

	// -----
	// Routes for officers management
	router.HandlerFunc(http.MethodPost,
		"/v1/officers",
		app.requireActivatedUser(app.requirePermission("officers:write", app.createOfficerHandler)))

	router.HandlerFunc(http.MethodGet,
		"/v1/officers/:id",
		app.requireActivatedUser(app.requirePermission("officers:read", app.displayOfficerHandler)))

	router.HandlerFunc(http.MethodPatch,
		"/v1/officers/:id",
		app.requireActivatedUser(app.requirePermission("officers:write", app.updateOfficerHandler)))

	router.HandlerFunc(http.MethodDelete,
		"/v1/officers/:id",
		app.requireActivatedUser(app.requirePermission("officers:write", app.deleteOfficerHandler)))

	router.HandlerFunc(http.MethodGet,
		"/v1/officers",
		app.requireActivatedUser(app.requirePermission("officers:read", app.listOfficersHandler)))
	// -----

	// -----
	// Routes for training courses management
	router.HandlerFunc(http.MethodPost,
		"/v1/courses",
		app.requireActivatedUser(app.requirePermission("courses:write", app.createTrainingCourseHandler)))

	router.HandlerFunc(http.MethodGet,
		"/v1/courses/:id",
		app.requireActivatedUser(app.requirePermission("courses:read", app.displayTrainingCourseHandler)))

	router.HandlerFunc(http.MethodPatch,
		"/v1/courses/:id",
		app.requireActivatedUser(app.requirePermission("courses:write", app.updateTrainingCourseHandler)))

	router.HandlerFunc(http.MethodDelete,
		"/v1/courses/:id",
		app.requireActivatedUser(app.requirePermission("courses:write", app.deleteTrainingCourseHandler)))

	router.HandlerFunc(http.MethodGet,
		"/v1/courses",
		app.requireActivatedUser(app.requirePermission("courses:read", app.listTrainingCoursesHandler)))
	// -----

	// -----
	// Routes for facilitators management
	router.HandlerFunc(http.MethodPost,
		"/v1/facilitators",
		app.requireActivatedUser(app.requirePermission("facilitators:write", app.createFacilitatorHandler)))

	router.HandlerFunc(http.MethodGet,
		"/v1/facilitators/:id",
		app.requireActivatedUser(app.requirePermission("facilitators:read", app.displayFacilitatorHandler)))

	router.HandlerFunc(http.MethodPatch,
		"/v1/facilitators/:id",
		app.requireActivatedUser(app.requirePermission("facilitators:write", app.updateFacilitatorHandler)))

	router.HandlerFunc(http.MethodDelete,
		"/v1/facilitators/:id",
		app.requireActivatedUser(app.requirePermission("facilitators:write", app.deleteFacilitatorHandler)))

	router.HandlerFunc(http.MethodGet,
		"/v1/facilitators",
		app.requireActivatedUser(app.requirePermission("facilitators:read", app.listFacilitatorsHandler)))
	// -----

	// -----
	// Routes for training sessions management
	router.HandlerFunc(http.MethodPost,
		"/v1/sessions",
		app.requireActivatedUser(app.requirePermission("sessions:write", app.createTrainingSessionHandler)))

	router.HandlerFunc(http.MethodGet,
		"/v1/sessions/:id",
		app.requireActivatedUser(app.requirePermission("sessions:read", app.displayTrainingSessionHandler)))

	router.HandlerFunc(http.MethodPatch,
		"/v1/sessions/:id",
		app.requireActivatedUser(app.requirePermission("sessions:write", app.updateTrainingSessionHandler)))

	router.HandlerFunc(http.MethodDelete,
		"/v1/sessions/:id",
		app.requireActivatedUser(app.requirePermission("sessions:write", app.deleteTrainingSessionHandler)))

	router.HandlerFunc(http.MethodGet,
		"/v1/sessions",
		app.requireActivatedUser(app.requirePermission("sessions:read", app.listTrainingSessionsHandler)))

	// Get all enrollments for a specific session
	router.HandlerFunc(http.MethodGet,
		"/v1/sessions/:id/enrollments",
		app.requireActivatedUser(app.requirePermission("training-records:read", app.listSessionEnrollmentsHandler)))
	// -----

	// -----
	// Routes for officer training records management
	// Enroll single officer
	router.HandlerFunc(http.MethodPost,
		"/v1/training",
		app.requireActivatedUser(app.requirePermission("training-records:write", app.enrollOfficerInTrainingHandler)))

	// Bulk enroll officers
	router.HandlerFunc(http.MethodPost,
		"/v1/training/bulk",
		app.requireActivatedUser(app.requirePermission("training-records:write", app.bulkEnrollOfficersHandler)))

	// Get specific training record
	router.HandlerFunc(http.MethodGet,
		"/v1/training/:id",
		app.requireActivatedUser(app.requirePermission("training-records:read", app.displayOfficerTrainingHandler)))

	// Update training record (attendance/completion)
	router.HandlerFunc(http.MethodPatch,
		"/v1/training/:id",
		app.requireActivatedUser(app.requirePermission("training-records:write", app.updateOfficerTrainingHandler)))

	// Delete training enrollment
	router.HandlerFunc(http.MethodDelete,
		"/v1/training/:id",
		app.requireActivatedUser(app.requirePermission("training-records:write", app.deleteOfficerTrainingHandler)))

	// List all training records
	router.HandlerFunc(http.MethodGet,
		"/v1/training",
		app.requireActivatedUser(app.requirePermission("training-records:read", app.listAllOfficerTrainingHandler)))

	// Get training history for a specific officer
	router.HandlerFunc(http.MethodGet,
		"/v1/officers/:id/training-records",
		app.requireActivatedUser(app.requirePermission("training-records:read", app.getOfficerTrainingHistoryHandler)))
	// -----

	// -----
	// Routes for reports
	// Officer training summary
	router.HandlerFunc(http.MethodGet,
		"/v1/reports/officers/:id/summary",
		app.requireActivatedUser(app.requirePermission("reports:read", app.getOfficerTrainingSummaryHandler)))

	// Formation training reports
	router.HandlerFunc(http.MethodGet,
		"/v1/reports/formations",
		app.requireActivatedUser(app.requirePermission("reports:read", app.getFormationTrainingReportHandler)))

	router.HandlerFunc(http.MethodGet,
		"/v1/reports/formations/:id",
		app.requireActivatedUser(app.requirePermission("reports:read", app.getFormationTrainingReportHandler)))

	// Course statistics
	router.HandlerFunc(http.MethodGet,
		"/v1/reports/courses",
		app.requireActivatedUser(app.requirePermission("reports:read", app.getCourseStatisticsHandler)))

	router.HandlerFunc(http.MethodGet,
		"/v1/reports/courses/:id",
		app.requireActivatedUser(app.requirePermission("reports:read", app.getCourseStatisticsHandler)))

	// Facilitator workload
	router.HandlerFunc(http.MethodGet,
		"/v1/reports/facilitators",
		app.requireActivatedUser(app.requirePermission("reports:read", app.getFacilitatorWorkloadHandler)))

	router.HandlerFunc(http.MethodGet,
		"/v1/reports/facilitators/:id",
		app.requireActivatedUser(app.requirePermission("reports:read", app.getFacilitatorWorkloadHandler)))

	// Regional statistics
	router.HandlerFunc(http.MethodGet,
		"/v1/reports/regions",
		app.requireActivatedUser(app.requirePermission("reports:read", app.getRegionalTrainingStatsHandler)))

	router.HandlerFunc(http.MethodGet,
		"/v1/reports/regions/:id",
		app.requireActivatedUser(app.requirePermission("reports:read", app.getRegionalTrainingStatsHandler)))
	// -----

	// -----
	// Routes for analytics
	// Training trends
	router.HandlerFunc(http.MethodGet,
		"/v1/analytics/trends",
		app.requireActivatedUser(app.requirePermission("analytics:read", app.getTrainingTrendsHandler)))

	// Course popularity
	router.HandlerFunc(http.MethodGet,
		"/v1/analytics/popular-courses",
		app.requireActivatedUser(app.requirePermission("analytics:read", app.getCoursePopularityHandler)))

	// Training gaps
	router.HandlerFunc(http.MethodGet,
		"/v1/analytics/training-gaps",
		app.requireActivatedUser(app.requirePermission("analytics:read", app.getTrainingGapsHandler)))

	// Top performers
	router.HandlerFunc(http.MethodGet,
		"/v1/analytics/top-performers",
		app.requireActivatedUser(app.requirePermission("analytics:read", app.getTopPerformersHandler)))

	// Upcoming sessions
	router.HandlerFunc(http.MethodGet,
		"/v1/analytics/upcoming-sessions",
		app.requireActivatedUser(app.requirePermission("analytics:read", app.getUpcomingSessionsHandler)))
	// -----

	router.HandlerFunc(http.MethodPost, "/v1/users", app.registerUserHandler)

	// We use PUT instead of POST because PUT is idempotent
	// and appropriate for this endpoint.  The activation
	// should only happens once, also we are not creating a resource
	router.HandlerFunc(http.MethodPut, "/v1/users/activated", app.activateUserHandler)

	router.HandlerFunc(http.MethodPost, "/v1/tokens/authentication", app.createAuthenticationTokenHandler)

	// Request sent first to recoverPanic()
	// then sent to enableCORS()
	// then sent to rateLimit()
	// finally it is sent to the router.

	// Expose expvar metrics for observability
	router.Handler(http.MethodGet,
		"/v1/observability/metrics",
		expvar.Handler())

	return app.metrics(app.recoverPanic(app.enableCORS(app.rateLimit((app.authenticate(router))))))
}

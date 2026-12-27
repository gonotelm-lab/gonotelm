package sourcesearch

import (
	"github.com/cloudwego/hertz/pkg/route"
)

func (s *Server) RegisterRoutes(g *route.RouterGroup) {
	notebookIdGroup := g.Group("/notebooks/:id")
	{
		searchSourcesGroup := notebookIdGroup.Group("/search-sources")
		{
			// POST /api/v1/notebooks/:id/search-sources
			searchSourcesGroup.POST("/", s.SearchSources)

			// GET /api/v1/notebooks/:id/sources-search
			searchSourcesGroup.GET("/", s.GetSearchSources)

			// POST /api/v1/notebooks/:id/sources-search/task/:task_id/poll
			searchSourcesGroup.POST("/task/:task_id/poll", s.PollSearchSourcesTask)

			// POST /api/v1/notebooks/:id/search-sources/accept
			searchSourcesGroup.POST("/accept", s.AcceptSearchSources)

			// POST /api/v1/notebooks/:id/search-sources/reject
			searchSourcesGroup.POST("/reject", s.RejectSearchSources)

			// POST /api/v1/notebooks/:id/search-sources/cancel
			searchSourcesGroup.POST("/cancel", s.CancelSearchSources)
		}
	}
}

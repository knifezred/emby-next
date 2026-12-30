package emby

import "net/http"

// registerRoutes wires the Emby-compatible API, extensions and admin routes.
func (s *Server) registerRoutes() {
	m := s.mux

	// Connection / system.
	m.HandleFunc("GET /System/Info/Public", s.handleSystemInfoPublic)
	m.HandleFunc("GET /System/Info", s.handleSystemInfo)
	m.HandleFunc("GET /System/Ping", s.handlePing)
	m.HandleFunc("GET /System/Configuration", s.handleSystemConfiguration)
	m.HandleFunc("GET /Branding/Configuration", s.handleBrandingConfiguration)

	// Users and sessions.
	m.HandleFunc("GET /Users/Public", s.handlePublicUsers)
	m.HandleFunc("GET /Users/Me", s.handleUsersMe)
	m.HandleFunc("POST /Users/AuthenticateByName", s.handleAuthenticateByName)
	m.HandleFunc("POST /Sessions/Logout", s.handleLogout)
	m.HandleFunc("GET /Sessions", s.handleSessions)
	m.HandleFunc("POST /Sessions/Capabilities", s.handleCapabilities)
	m.HandleFunc("POST /Sessions/Capabilities/Full", s.handleCapabilities)
	m.HandleFunc("GET /Users/{userId}", s.handleGetUser)
	m.HandleFunc("GET /Users/{userId}/Views", s.handleViews)
	m.HandleFunc("GET /Users/{userId}/Items", s.handleUserItems)
	m.HandleFunc("GET /Users/{userId}/Items/Latest", s.handleLatest)
	m.HandleFunc("GET /Users/{userId}/Items/Resume", s.handleResume)
	m.HandleFunc("GET /Users/{userId}/Items/Counts", s.handleCounts)
	m.HandleFunc("GET /Users/{userId}/Items/{itemId}", s.handleUserItemDetail)
	m.HandleFunc("GET /Users/{userId}/Items/{itemId}/SpecialFeatures", s.handleSpecialFeatures)
	m.HandleFunc("POST /Users/{userId}/Items/{itemId}/UserData", s.handleUpdateUserData)
	m.HandleFunc("POST /Users/{userId}/PlayedItems/{itemId}", s.handleMarkPlayed)
	m.HandleFunc("DELETE /Users/{userId}/PlayedItems/{itemId}", s.handleMarkUnplayed)
	m.HandleFunc("POST /Users/{userId}/FavoriteItems/{itemId}", s.handleAddFavorite)
	m.HandleFunc("DELETE /Users/{userId}/FavoriteItems/{itemId}", s.handleRemoveFavorite)
	m.HandleFunc("GET /Users/{userId}/Items/{itemId}/Images/{imageType}", s.handleItemImage)
	m.HandleFunc("GET /Users/{userId}/Items/{itemId}/Images/{imageType}/{imageIndex}", s.handleItemImage)

	// Items without user path (UserId via query or token).
	m.HandleFunc("GET /Items", s.handleItems)
	m.HandleFunc("GET /Items/{itemId}", s.handleItemDetail)
	m.HandleFunc("GET /Items/{itemId}/Images/{imageType}", s.handleItemImage)
	m.HandleFunc("GET /Items/{itemId}/Images/{imageType}/{imageIndex}", s.handleItemImage)

	// Search and auxiliary browse endpoints.
	m.HandleFunc("GET /Search/Hints", s.handleSearchHints)
	m.HandleFunc("GET /Genres", s.handleGenres)
	m.HandleFunc("GET /Shows/NextUp", s.handleNextUp)

	// Collections (BoxSets).
	m.HandleFunc("GET /Collections", s.handleListCollections)
	m.HandleFunc("GET /BoxSets", s.handleListCollections)
	m.HandleFunc("POST /Collections", s.handleCreateCollection)
	m.HandleFunc("POST /Collections/{collectionId}", s.handleRenameCollection)
	m.HandleFunc("DELETE /Collections/{collectionId}", s.handleDeleteCollection)
	m.HandleFunc("GET /Collections/{collectionId}/Items", s.handleCollectionItems)
	m.HandleFunc("POST /Collections/{collectionId}/Items", s.handleAddCollectionItems)
	m.HandleFunc("DELETE /Collections/{collectionId}/Items", s.handleRemoveCollectionItems)

	// Playback endpoints are explicitly deferred: return 501 + record the miss.
	m.HandleFunc("POST /Items/{itemId}/PlaybackInfo", s.handleNotImplemented)
	m.HandleFunc("GET /Items/{itemId}/PlaybackInfo", s.handleNotImplemented)
	m.HandleFunc("POST /Users/{userId}/PlayingItems/{itemId}", s.handleNotImplemented)
	m.HandleFunc("DELETE /Users/{userId}/PlayingItems/{itemId}", s.handleNotImplemented)
	m.HandleFunc("POST /Users/{userId}/PlayingItems/{itemId}/Progress", s.handleNotImplemented)
	m.HandleFunc("POST /Items/{itemId}/PlaybackStarted", s.handleNotImplemented)
	m.HandleFunc("POST /Items/{itemId}/PlaybackStopped", s.handleNotImplemented)
	m.HandleFunc("POST /Sessions/Playing", s.handleNotImplemented)
	m.HandleFunc("POST /Sessions/Playing/Progress", s.handleNotImplemented)
	m.HandleFunc("POST /Sessions/Playing/Stopped", s.handleNotImplemented)
	m.HandleFunc("/Videos/", s.handleNotImplemented)
	m.HandleFunc("/Audio/", s.handleNotImplemented)

	// EmbyNext extensions (Web detail + admin).
	m.HandleFunc("GET /EmbyNext/Items/{itemId}/Resources", s.handleItemResources)
	m.HandleFunc("GET /EmbyNext/Items/{itemId}/Collections", s.handleMovieCollections)
	m.HandleFunc("GET /EmbyNext/Facets", s.handleFacets)
	m.HandleFunc("PATCH /EmbyNext/Items/{itemId}", s.handleItemMetadataPatch)

	// EmbyNext admin extensions: media, metadata, people/tags, system.
	m.HandleFunc("GET /EmbyNext/Admin/Resources", s.handleAdminResources)
	m.HandleFunc("GET /EmbyNext/Admin/Files", s.handleAdminFiles)
	m.HandleFunc("GET /EmbyNext/Admin/Files/{id}", s.handleAdminFileDetail)
	m.HandleFunc("GET /EmbyNext/Admin/Duplicates", s.handleAdminDuplicates)
	m.HandleFunc("GET /EmbyNext/Admin/Metadata/{id}", s.handleAdminMetadataGet)
	m.HandleFunc("POST /EmbyNext/Admin/Metadata/WriteNFO", s.handleAdminWriteNFO)
	m.HandleFunc("GET /EmbyNext/Admin/People", s.handleAdminPeopleList)
	m.HandleFunc("PATCH /EmbyNext/Admin/People/{id}", s.handleAdminPersonAction)
	m.HandleFunc("POST /EmbyNext/Admin/Facets/Rename", s.handleAdminFacetsRename)
	m.HandleFunc("POST /EmbyNext/Admin/Facets/Delete", s.handleAdminFacetsDelete)
	m.HandleFunc("GET /EmbyNext/Admin/Storage", s.handleAdminStorage)
	m.HandleFunc("GET /EmbyNext/Admin/Settings", s.handleAdminSettingsGet)
	m.HandleFunc("PUT /EmbyNext/Admin/Settings", s.handleAdminSettingsPut)
	m.HandleFunc("GET /EmbyNext/Admin/Logs", s.handleAdminLogs)
	m.HandleFunc("GET /EmbyNext/Admin/Status", s.handleAdminStatus)
	m.HandleFunc("GET /EmbyNext/Admin/Libraries", s.handleAdminLibraries)
	m.HandleFunc("POST /EmbyNext/Admin/Scan", s.handleAdminScan)
	m.HandleFunc("GET /EmbyNext/Admin/ScanRuns", s.handleAdminScanRuns)
	m.HandleFunc("GET /EmbyNext/Admin/CompatMisses", s.handleAdminCompatMisses)
	m.HandleFunc("GET /EmbyNext/Admin/Anomalies", s.handleAdminAnomalies)
	m.HandleFunc("GET /EmbyNext/Admin/Users", s.handleAdminUsers)
	m.HandleFunc("POST /EmbyNext/Admin/Users", s.handleAdminUsers)
	m.HandleFunc("DELETE /EmbyNext/Admin/Users/{id}", s.handleAdminUserAction)
	m.HandleFunc("POST /EmbyNext/Admin/Users/{id}/Password", s.handleAdminUserAction)
	m.HandleFunc("POST /EmbyNext/Admin/Cache/Clear", s.handleAdminCacheClear)

	// Catch-all for unsupported client requests.
	m.HandleFunc("/", s.handleUnmatched)
}

var _ = http.StatusOK

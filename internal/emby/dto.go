package emby

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// ID namespaces: movies use their SQLite rowid directly (starting at 1).
// Collections and library views live in reserved high ranges so a single
// Emby item ID namespace can address every item type.
const (
	collectionIDBase = int64(1_000_000_000)
	viewIDBase       = int64(900_000_000)
	boxSetsViewID    = int64(900_000_999)
)

func viewItemID(libraryID int64) string {
	return strconv.FormatInt(viewIDBase+libraryID, 10)
}

func collectionItemID(collectionID int64) string {
	return strconv.FormatInt(collectionIDBase+collectionID, 10)
}

// parseCollectionItemID returns the SQLite collection id for an Emby item id.
func parseCollectionItemID(id string) (int64, bool) {
	n, err := strconv.ParseInt(id, 10, 64)
	if err != nil || n < collectionIDBase {
		return 0, false
	}
	return n - collectionIDBase, true
}

// parseViewItemID returns the library id for a view item id.
func parseViewItemID(id string) (int64, bool) {
	n, err := strconv.ParseInt(id, 10, 64)
	if err != nil || n < viewIDBase || n >= collectionIDBase {
		return 0, false
	}
	if n == boxSetsViewID {
		return 0, false
	}
	return n - viewIDBase, true
}

// NameIDPair is an Emby NameGuidPair.
type NameIDPair struct {
	Name string `json:"Name"`
	Id   string `json:"Id,omitempty"`
}

// BaseItemPerson is an Emby person reference on an item.
type BaseItemPerson struct {
	Name            string            `json:"Name"`
	Id              string            `json:"Id"`
	Role            string            `json:"Role,omitempty"`
	Type            string            `json:"Type"`
	PrimaryImageTag string            `json:"PrimaryImageTag,omitempty"`
	ProviderIds     map[string]string `json:"ProviderIds,omitempty"`
}

// UserItemDataDto is per-user state for an item.
type UserItemDataDto struct {
	PlaybackPositionTicks int64   `json:"PlaybackPositionTicks"`
	PlayCount             int     `json:"PlayCount"`
	IsFavorite            bool    `json:"IsFavorite"`
	Played                bool    `json:"Played"`
	LastPlayedDate        string  `json:"LastPlayedDate,omitempty"`
	PlayedPercentage      float64 `json:"PlayedPercentage,omitempty"`
	UnplayedItemCount     int     `json:"UnplayedItemCount,omitempty"`
}

// MediaSourceInfo is a version/resource entry exposed for detail responses.
type MediaSourceInfo struct {
	Protocol                string `json:"Protocol"`
	Id                      string `json:"Id"`
	Path                    string `json:"Path,omitempty"`
	Type                    string `json:"Type"`
	Container               string `json:"Container,omitempty"`
	Name                    string `json:"Name"`
	IsRemote                bool   `json:"IsRemote"`
	SupportsDirectPlay      bool   `json:"SupportsDirectPlay"`
	SupportsDirectStream    bool   `json:"SupportsDirectStream"`
	SupportsTranscoding     bool   `json:"SupportsTranscoding"`
	RunTimeTicks            int64  `json:"RunTimeTicks,omitempty"`
	MediaStreams            []any  `json:"MediaStreams"`
	DefaultAudioStreamIndex *int   `json:"DefaultAudioStreamIndex,omitempty"`
	Size                    int64  `json:"Size,omitempty"`
	VersionName             string `json:"-"`
}

// BaseItemDto is the Emby item representation.
type BaseItemDto struct {
	Name                    string            `json:"Name"`
	ServerId                string            `json:"ServerId"`
	Id                      string            `json:"Id"`
	Type                    string            `json:"Type"`
	MediaType               string            `json:"MediaType,omitempty"`
	IsFolder                bool              `json:"IsFolder"`
	CollectionType          string            `json:"CollectionType,omitempty"`
	Overview                string            `json:"Overview,omitempty"`
	Taglines                []string          `json:"Taglines,omitempty"`
	ProductionYear          int               `json:"ProductionYear,omitempty"`
	PremiereDate            string            `json:"PremiereDate,omitempty"`
	RunTimeTicks            int64             `json:"RunTimeTicks,omitempty"`
	OfficialRating          string            `json:"OfficialRating,omitempty"`
	CommunityRating         float64           `json:"CommunityRating,omitempty"`
	CriticRating            float64           `json:"CriticRating,omitempty"`
	Genres                  []string          `json:"Genres,omitempty"`
	Tags                    []string          `json:"Tags,omitempty"`
	Studios                 []NameIDPair      `json:"Studios,omitempty"`
	People                  []BaseItemPerson  `json:"People,omitempty"`
	ProviderIds             map[string]string `json:"ProviderIds,omitempty"`
	ImageTags               map[string]string `json:"ImageTags"`
	BackdropImageTags       []string          `json:"BackdropImageTags"`
	ParentBackdropItemId    string            `json:"ParentBackdropItemId,omitempty"`
	ParentBackdropImageTags []string          `json:"ParentBackdropImageTags,omitempty"`
	UserData                *UserItemDataDto  `json:"UserData,omitempty"`
	LocationType            string            `json:"LocationType,omitempty"`
	Path                    string            `json:"Path,omitempty"`
	SortName                string            `json:"SortName,omitempty"`
	DateCreated             string            `json:"DateCreated,omitempty"`
	Etag                    string            `json:"Etag,omitempty"`
	ChildCount              int               `json:"ChildCount,omitempty"`
	RecursiveItemCount      int               `json:"RecursiveItemCount,omitempty"`
	MediaSources            []MediaSourceInfo `json:"MediaSources,omitempty"`
	MediaStreams            []any             `json:"MediaStreams,omitempty"`
	ProductionLocations     []string          `json:"ProductionLocations,omitempty"`
	RemoteTrailers          []any             `json:"RemoteTrailers,omitempty"`
	SpecialFeatureCount     int               `json:"SpecialFeatureCount,omitempty"`
	LocalTrailerCount       int               `json:"LocalTrailerCount,omitempty"`
	CanDelete               bool              `json:"CanDelete,omitempty"`
	CanDownload             bool              `json:"CanDownload"`
	LockedFields            []string          `json:"LockedFields,omitempty"`
	Container               string            `json:"Container,omitempty"`
	VideoType               string            `json:"VideoType,omitempty"`
	MediaTypeList           []string          `json:"-"`
}

// QueryResult wraps paginated item responses.
type QueryResult struct {
	Items            []BaseItemDto `json:"Items"`
	TotalRecordCount int           `json:"TotalRecordCount"`
	StartIndex       int           `json:"StartIndex"`
}

// UserDto is the Emby user representation.
type UserDto struct {
	Name                  string      `json:"Name"`
	ServerId              string      `json:"ServerId"`
	Id                    string      `json:"Id"`
	HasPassword           bool        `json:"HasPassword"`
	HasConfiguredPassword bool        `json:"HasConfiguredPassword"`
	PrimaryImageTag       string      `json:"PrimaryImageTag,omitempty"`
	LastLoginDate         string      `json:"LastLoginDate,omitempty"`
	LastActivityDate      string      `json:"LastActivityDate,omitempty"`
	DateCreated           string      `json:"DateCreated,omitempty"`
	ConnectedCamerasCount int         `json:"ConnectedCamerasCount,omitempty"`
	Policy                *UserPolicy `json:"Policy,omitempty"`
	Configuration         any         `json:"Configuration,omitempty"`
}

// UserPolicy is the subset of user policy clients may inspect.
type UserPolicy struct {
	IsAdministrator       bool     `json:"IsAdministrator"`
	IsHidden              bool     `json:"IsHidden"`
	IsDisabled            bool     `json:"IsDisabled"`
	EnableAllFolders      bool     `json:"EnableAllFolders"`
	EnabledFolders        []string `json:"EnabledFolders"`
	EnableRemoteAccess    bool     `json:"EnableRemoteAccess"`
	EnableDownload        bool     `json:"EnableDownload"`
	EnableLiveTvAccess    bool     `json:"EnableLiveTvAccess"`
	EnableContentDeletion bool     `json:"EnableContentDeletion"`
	BlockedTags           []string `json:"BlockedTags"`
	AllowedTags           []string `json:"AllowedTags"`
	EnableSyncTranscoding bool     `json:"EnableSyncTranscoding"`
}

// AuthenticationResult is returned by POST /Users/AuthenticateByName.
type AuthenticationResult struct {
	User               UserDto     `json:"User"`
	SessionInfo        SessionInfo `json:"SessionInfo"`
	AccessToken        string      `json:"AccessToken"`
	ServerId           string      `json:"ServerId"`
	AuthenticationInfo AuthInfo    `json:"AuthenticationInfo"`
}

// AuthInfo echoes the authenticated user (never the password).
type AuthInfo struct {
	Username string `json:"Username"`
	Password string `json:"Password"`
	UserId   string `json:"UserId"`
}

// SessionInfo is a lightweight session description.
type SessionInfo struct {
	Id                    string       `json:"Id"`
	UserId                string       `json:"UserId"`
	UserName              string       `json:"UserName"`
	Client                string       `json:"Client"`
	DeviceId              string       `json:"DeviceId"`
	DeviceName            string       `json:"DeviceName"`
	ApplicationVersion    string       `json:"ApplicationVersion"`
	ServerId              string       `json:"ServerId"`
	LastActivityDate      string       `json:"LastActivityDate,omitempty"`
	DateCreated           string       `json:"DateCreated,omitempty"`
	SupportsRemoteControl bool         `json:"SupportsRemoteControl"`
	NowPlayingItem        *BaseItemDto `json:"NowPlayingItem,omitempty"`
}

// embyTime converts stored timestamps or dates into Emby's 7-digit fraction UTC form.
func embyTime(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	layouts := []string{
		"2006-01-02T15:04:05.000Z",
		"2006-01-02T15:04:05Z",
		time.RFC3339Nano,
		"2006-01-02",
	}
	for _, l := range layouts {
		if t, err := time.Parse(l, s); err == nil {
			return formatEmbyTime(t)
		}
	}
	return s
}

func formatEmbyTime(t time.Time) string {
	return t.UTC().Format("2006-01-02T15:04:05") + ".0000000Z"
}

func userItemDataFromRow(played bool, favorite bool, playCount int64, position int64, lastPlayed string) *UserItemDataDto {
	ud := &UserItemDataDto{
		PlaybackPositionTicks: position,
		PlayCount:             int(playCount),
		IsFavorite:            favorite,
		Played:                played,
	}
	if lastPlayed != "" {
		ud.LastPlayedDate = embyTime(lastPlayed)
	}
	return ud
}

func emptyUserData() *UserItemDataDto {
	return &UserItemDataDto{}
}

func serverItemPath(id string) string {
	return fmt.Sprintf("emby-next:item:%s", id)
}

// etag computes a stable short entity tag for cache validation.
func etagFor(parts ...string) string {
	s := strings.Join(parts, "|")
	if len(s) > 40 {
		s = s[:40]
	}
	return s
}

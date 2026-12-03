package fortniteapicom

import (
	"errors"
	"fmt"
	"net/url"
	"reflect"
	"slices"
	"strconv"
	"strings"

	"golang.org/x/text/language"
)

type CosmeticSearchMatchMethod string

const (
	CosmeticSearchMatchMethodFull     CosmeticSearchMatchMethod = "full" // default
	CosmeticSearchMatchMethodContains CosmeticSearchMatchMethod = "contains"
	CosmeticSearchMatchMethodStarts   CosmeticSearchMatchMethod = "starts"
	CosmeticSearchMatchMethodEnds     CosmeticSearchMatchMethod = "ends"
)

type CosmeticSearchOptions struct {
	Language            string `url:"language"`
	SearchLanguage      string `url:"searchLanguage"`
	MatchMethod         string `url:"matchMethod"`
	ID                  string `url:"id,required"`
	Name                string `url:"name,required"`
	Description         string `url:"description,required"`
	Type                string `url:"type,required"`
	DisplayType         string `url:"displayType,required"`
	BackendType         string `url:"backendType,required"`
	Rarity              string `url:"rarity,required"`
	DisplayRarity       string `url:"displayRarity,required"`
	BackendRarity       string `url:"backendRarity,required"`
	HasSeries           *bool  `url:"hasSeries,required"`
	Series              string `url:"series,required"`
	BackendSeries       string `url:"backendSeries,required"`
	HasSet              *bool  `url:"hasSet,required"`
	Set                 string `url:"set,required"`
	SetText             string `url:"setText,required"`
	BackendSet          string `url:"backendSet,required"`
	HasIntroduction     *bool  `url:"hasIntroduction,required"`
	BackendIntroduction *int   `url:"backendIntroduction,required"`
	IntroductionChapter string `url:"introductionChapter,required"`
	IntroductionSeason  string `url:"introductionSeason,required"`
	HasFeaturedImage    *bool  `url:"hasFeaturedImage,required"`
	HasVariants         *bool  `url:"hasVariants,required"`
	HasGameplayTags     *bool  `url:"hasGameplayTags,required"`
	GameplayTag         string `url:"gameplayTag,required"`
	HasMetaTags         *bool  `url:"hasMetaTags,required"`
	MetaTag             string `url:"metaTag,required"`
	HasDynamicPakID     *bool  `url:"hasDynamicPakId,required"`
	DynamicPakID        string `url:"dynamicPakId,required"`
	Added               *int64 `url:"added,required"`
	AddedSince          *int64 `url:"addedSince,required"`
	UnseenFor           *int   `url:"unseenFor,required"`
	LastAppearance      *int64 `url:"lastAppearance,required"`
}

func NewCosmeticSearchOptions() *CosmeticSearchOptions {
	return &CosmeticSearchOptions{}
}

func (o CosmeticSearchOptions) Query() (url.Values, error) {
	query := make(url.Values)
	hasRequired := false

	v := reflect.ValueOf(o)
	t := v.Type()

	for i := 0; i < v.NumField(); i++ {
		field := v.Field(i)
		tag := t.Field(i).Tag.Get("url")

		name, options, _ := strings.Cut(tag, ",")

		if name == "" || name == "-" || field.IsZero() {
			continue
		}

		if field.Kind() == reflect.Pointer {
			field = field.Elem()
		}

		switch field.Kind() {
		case reflect.String:
			query.Set(name, field.String())

		case reflect.Bool:
			query.Set(name, strconv.FormatBool(field.Bool()))

		case reflect.Int, reflect.Int8, reflect.Int16,
			reflect.Int32, reflect.Int64:
			query.Set(name, strconv.FormatInt(field.Int(), 10))

		default:
			return nil, fmt.Errorf(
				"unsupported field type: %s", field.Type(),
			)
		}

		if slices.Contains(strings.Split(options, ","), "required") {
			hasRequired = true
		}
	}

	if !hasRequired {
		return nil, errors.New("at least one search filter is required")
	}

	return query, nil
}

// WithLanguage sets the output language.
func (o *CosmeticSearchOptions) WithLanguage(lang language.Tag) *CosmeticSearchOptions {
	o.Language = lang.String()
	return o
}

// WithSearchLanguage sets the search language.
func (o *CosmeticSearchOptions) WithSearchLanguage(lang language.Tag) *CosmeticSearchOptions {
	o.SearchLanguage = lang.String()
	return o
}

// WithMatchMethod Sets the CosmeticSearchMatchMethod for strings (full / contains / starts / ends).
func (o *CosmeticSearchOptions) WithMatchMethod(matchMethod CosmeticSearchMatchMethod) *CosmeticSearchOptions {
	o.MatchMethod = string(matchMethod)
	return o
}

// WithID sets the id.
func (o *CosmeticSearchOptions) WithID(id string) *CosmeticSearchOptions {
	o.ID = id
	return o
}

// WithName sets the name.
func (o *CosmeticSearchOptions) WithName(name string) *CosmeticSearchOptions {
	o.Name = name
	return o
}

// WithDescription sets the description.
func (o *CosmeticSearchOptions) WithDescription(description string) *CosmeticSearchOptions {
	o.Description = description
	return o
}

// WithType sets the type.
func (o *CosmeticSearchOptions) WithType(typ string) *CosmeticSearchOptions {
	o.Type = typ
	return o
}

// WithDisplayType sets the display type.
func (o *CosmeticSearchOptions) WithDisplayType(displayType string) *CosmeticSearchOptions {
	o.DisplayType = displayType
	return o
}

// WithBackendType sets the backend type.
func (o *CosmeticSearchOptions) WithBackendType(backendType string) *CosmeticSearchOptions {
	o.BackendType = backendType
	return o
}

// WithRarity sets the rarity.
func (o *CosmeticSearchOptions) WithRarity(rarity string) *CosmeticSearchOptions {
	o.Rarity = rarity
	return o
}

// WithDisplayRarity sets the display rarity.
func (o *CosmeticSearchOptions) WithDisplayRarity(displayRarity string) *CosmeticSearchOptions {
	o.DisplayRarity = displayRarity
	return o
}

// WithBackendRarity sets the backend rarity.
func (o *CosmeticSearchOptions) WithBackendRarity(backendRarity string) *CosmeticSearchOptions {
	o.BackendRarity = backendRarity
	return o
}

// WithHasSeries sets whether there is a series.
func (o *CosmeticSearchOptions) WithHasSeries(hasSeries bool) *CosmeticSearchOptions {
	o.HasSeries = new(hasSeries)
	return o
}

// WithSeries sets the series.
func (o *CosmeticSearchOptions) WithSeries(series string) *CosmeticSearchOptions {
	o.Series = series
	return o
}

// WithBackendSeries sets the backend series.
func (o *CosmeticSearchOptions) WithBackendSeries(backendSeries string) *CosmeticSearchOptions {
	o.BackendSeries = backendSeries
	return o
}

// WithHasSet sets whether there is a set.
func (o *CosmeticSearchOptions) WithHasSet(hasSet bool) *CosmeticSearchOptions {
	o.HasSet = new(hasSet)
	return o
}

// WithSet sets the set.
func (o *CosmeticSearchOptions) WithSet(set string) *CosmeticSearchOptions {
	o.Set = set
	return o
}

// WithSetText sets the set text.
func (o *CosmeticSearchOptions) WithSetText(setText string) *CosmeticSearchOptions {
	o.SetText = setText
	return o
}

// WithBackendSet sets the backend set.
func (o *CosmeticSearchOptions) WithBackendSet(backendSet string) *CosmeticSearchOptions {
	o.BackendSet = backendSet
	return o
}

// WithHasIntroduction sets whether there is an introduction.
func (o *CosmeticSearchOptions) WithHasIntroduction(hasIntroduction bool) *CosmeticSearchOptions {
	o.HasIntroduction = new(hasIntroduction)
	return o
}

// WithBackendIntroduction sets the introduction backend value.
func (o *CosmeticSearchOptions) WithBackendIntroduction(backendIntroduction int) *CosmeticSearchOptions {
	o.BackendIntroduction = new(backendIntroduction)
	return o
}

// WithIntroductionChapter sets the introduction chapter.
func (o *CosmeticSearchOptions) WithIntroductionChapter(introductionChapter string) *CosmeticSearchOptions {
	o.IntroductionChapter = introductionChapter
	return o
}

// WithIntroductionSeason sets the introduction season.
func (o *CosmeticSearchOptions) WithIntroductionSeason(introductionSeason string) *CosmeticSearchOptions {
	o.IntroductionSeason = introductionSeason
	return o
}

// WithHasFeaturedImage sets whether there is a featuredImage.
func (o *CosmeticSearchOptions) WithHasFeaturedImage(hasFeaturedImage bool) *CosmeticSearchOptions {
	o.HasFeaturedImage = new(hasFeaturedImage)
	return o
}

// WithHasVariants sets whether there are variants.
func (o *CosmeticSearchOptions) WithHasVariants(hasVariants bool) *CosmeticSearchOptions {
	o.HasVariants = new(hasVariants)
	return o
}

// WithHasGameplayTags sets whether there are gameplay tags.
func (o *CosmeticSearchOptions) WithHasGameplayTags(hasGameplayTags bool) *CosmeticSearchOptions {
	o.HasGameplayTags = new(hasGameplayTags)
	return o
}

// WithGameplayTag sets the gameplay tag.
func (o *CosmeticSearchOptions) WithGameplayTag(gameplayTag string) *CosmeticSearchOptions {
	o.GameplayTag = gameplayTag
	return o
}

// WithHasMetaTags sets whether there are meta tags.
func (o *CosmeticSearchOptions) WithHasMetaTags(hasMetaTags bool) *CosmeticSearchOptions {
	o.HasMetaTags = new(hasMetaTags)
	return o
}

// WithMetaTag sets the meta tag.
func (o *CosmeticSearchOptions) WithMetaTag(metaTag string) *CosmeticSearchOptions {
	o.MetaTag = metaTag
	return o
}

// WithHasDynamicPakID sets whether a dynamic pak id is set.
func (o *CosmeticSearchOptions) WithHasDynamicPakID(hasDynamicPakID bool) *CosmeticSearchOptions {
	o.HasDynamicPakID = new(hasDynamicPakID)
	return o
}

// WithDynamicPakID sets the dynamic pak id.
func (o *CosmeticSearchOptions) WithDynamicPakID(dynamicPakID string) *CosmeticSearchOptions {
	o.DynamicPakID = dynamicPakID
	return o
}

// WithAdded sets the added date.
func (o *CosmeticSearchOptions) WithAdded(added int64) *CosmeticSearchOptions {
	o.Added = new(added)
	return o
}

// WithAddedSince sets the date since it was added.
func (o *CosmeticSearchOptions) WithAddedSince(addedSince int64) *CosmeticSearchOptions {
	o.AddedSince = new(addedSince)
	return o
}

// WithUnseenFor sets for how long its unseen.
func (o *CosmeticSearchOptions) WithUnseenFor(unseenFor int) *CosmeticSearchOptions {
	o.UnseenFor = new(unseenFor)
	return o
}

// WithLastAppearance sets the last appearance date.
func (o *CosmeticSearchOptions) WithLastAppearance(lastAppearance int64) *CosmeticSearchOptions {
	o.LastAppearance = new(lastAppearance)
	return o
}

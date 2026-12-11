import { queryParams, type RouteQueryOptions, type RouteDefinition, type RouteFormDefinition } from './../../../../wayfinder'
/**
* @see \App\Http\Controllers\App\GiphyController::search
* @see app/Http/Controllers/App/GiphyController.php:19
* @route '/media/giphy/search'
*/
export const search = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: search.url(options),
    method: 'get',
})

search.definition = {
    methods: ["get","head"],
    url: '/media/giphy/search',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\App\GiphyController::search
* @see app/Http/Controllers/App/GiphyController.php:19
* @route '/media/giphy/search'
*/
search.url = (options?: RouteQueryOptions) => {
    return search.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\GiphyController::search
* @see app/Http/Controllers/App/GiphyController.php:19
* @route '/media/giphy/search'
*/
search.get = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: search.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\GiphyController::search
* @see app/Http/Controllers/App/GiphyController.php:19
* @route '/media/giphy/search'
*/
search.head = (options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: search.url(options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\App\GiphyController::search
* @see app/Http/Controllers/App/GiphyController.php:19
* @route '/media/giphy/search'
*/
const searchForm = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: search.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\GiphyController::search
* @see app/Http/Controllers/App/GiphyController.php:19
* @route '/media/giphy/search'
*/
searchForm.get = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: search.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\GiphyController::search
* @see app/Http/Controllers/App/GiphyController.php:19
* @route '/media/giphy/search'
*/
searchForm.head = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: search.url({
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'HEAD',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'get',
})

search.form = searchForm

/**
* @see \App\Http\Controllers\App\GiphyController::trending
* @see app/Http/Controllers/App/GiphyController.php:27
* @route '/media/giphy/trending'
*/
export const trending = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: trending.url(options),
    method: 'get',
})

trending.definition = {
    methods: ["get","head"],
    url: '/media/giphy/trending',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\App\GiphyController::trending
* @see app/Http/Controllers/App/GiphyController.php:27
* @route '/media/giphy/trending'
*/
trending.url = (options?: RouteQueryOptions) => {
    return trending.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\GiphyController::trending
* @see app/Http/Controllers/App/GiphyController.php:27
* @route '/media/giphy/trending'
*/
trending.get = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: trending.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\GiphyController::trending
* @see app/Http/Controllers/App/GiphyController.php:27
* @route '/media/giphy/trending'
*/
trending.head = (options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: trending.url(options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\App\GiphyController::trending
* @see app/Http/Controllers/App/GiphyController.php:27
* @route '/media/giphy/trending'
*/
const trendingForm = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: trending.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\GiphyController::trending
* @see app/Http/Controllers/App/GiphyController.php:27
* @route '/media/giphy/trending'
*/
trendingForm.get = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: trending.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\GiphyController::trending
* @see app/Http/Controllers/App/GiphyController.php:27
* @route '/media/giphy/trending'
*/
trendingForm.head = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: trending.url({
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'HEAD',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'get',
})

trending.form = trendingForm

const giphy = {
    search: Object.assign(search, search),
    trending: Object.assign(trending, trending),
}

export default giphy
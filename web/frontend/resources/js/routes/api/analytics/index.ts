import { queryParams, type RouteQueryOptions, type RouteDefinition, type RouteFormDefinition } from './../../../wayfinder'
import publications from './publications'
/**
* @see \App\Http\Controllers\Api\AnalyticsController::index
* @see app/Http/Controllers/Api/AnalyticsController.php:18
* @route '/api/analytics'
*/
export const index = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: index.url(options),
    method: 'get',
})

index.definition = {
    methods: ["get","head"],
    url: '/api/analytics',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\Api\AnalyticsController::index
* @see app/Http/Controllers/Api/AnalyticsController.php:18
* @route '/api/analytics'
*/
index.url = (options?: RouteQueryOptions) => {
    return index.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\Api\AnalyticsController::index
* @see app/Http/Controllers/Api/AnalyticsController.php:18
* @route '/api/analytics'
*/
index.get = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: index.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Api\AnalyticsController::index
* @see app/Http/Controllers/Api/AnalyticsController.php:18
* @route '/api/analytics'
*/
index.head = (options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: index.url(options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\Api\AnalyticsController::index
* @see app/Http/Controllers/Api/AnalyticsController.php:18
* @route '/api/analytics'
*/
const indexForm = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: index.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Api\AnalyticsController::index
* @see app/Http/Controllers/Api/AnalyticsController.php:18
* @route '/api/analytics'
*/
indexForm.get = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: index.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Api\AnalyticsController::index
* @see app/Http/Controllers/Api/AnalyticsController.php:18
* @route '/api/analytics'
*/
indexForm.head = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: index.url({
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'HEAD',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'get',
})

index.form = indexForm

const analytics = {
    index: Object.assign(index, index),
    publications: Object.assign(publications, publications),
}

export default analytics
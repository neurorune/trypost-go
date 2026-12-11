import { queryParams, type RouteQueryOptions, type RouteDefinition, type RouteFormDefinition } from './../../../wayfinder'
/**
* @see \App\Http\Controllers\Api\RepurposeController::index
* @see app/Http/Controllers/Api/RepurposeController.php:113
* @route '/api/repurpose-source-formats'
*/
export const index = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: index.url(options),
    method: 'get',
})

index.definition = {
    methods: ["get","head"],
    url: '/api/repurpose-source-formats',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\Api\RepurposeController::index
* @see app/Http/Controllers/Api/RepurposeController.php:113
* @route '/api/repurpose-source-formats'
*/
index.url = (options?: RouteQueryOptions) => {
    return index.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\Api\RepurposeController::index
* @see app/Http/Controllers/Api/RepurposeController.php:113
* @route '/api/repurpose-source-formats'
*/
index.get = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: index.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Api\RepurposeController::index
* @see app/Http/Controllers/Api/RepurposeController.php:113
* @route '/api/repurpose-source-formats'
*/
index.head = (options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: index.url(options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\Api\RepurposeController::index
* @see app/Http/Controllers/Api/RepurposeController.php:113
* @route '/api/repurpose-source-formats'
*/
const indexForm = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: index.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Api\RepurposeController::index
* @see app/Http/Controllers/Api/RepurposeController.php:113
* @route '/api/repurpose-source-formats'
*/
indexForm.get = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: index.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Api\RepurposeController::index
* @see app/Http/Controllers/Api/RepurposeController.php:113
* @route '/api/repurpose-source-formats'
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

const repurposeSourceFormats = {
    index: Object.assign(index, index),
}

export default repurposeSourceFormats
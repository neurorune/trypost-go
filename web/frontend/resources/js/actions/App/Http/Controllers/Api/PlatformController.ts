import { queryParams, type RouteQueryOptions, type RouteDefinition, type RouteFormDefinition } from './../../../../../wayfinder'
/**
* @see \App\Http\Controllers\Api\PlatformController::contentTypes
* @see app/Http/Controllers/Api/PlatformController.php:18
* @route '/api/content-types'
*/
export const contentTypes = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: contentTypes.url(options),
    method: 'get',
})

contentTypes.definition = {
    methods: ["get","head"],
    url: '/api/content-types',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\Api\PlatformController::contentTypes
* @see app/Http/Controllers/Api/PlatformController.php:18
* @route '/api/content-types'
*/
contentTypes.url = (options?: RouteQueryOptions) => {
    return contentTypes.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\Api\PlatformController::contentTypes
* @see app/Http/Controllers/Api/PlatformController.php:18
* @route '/api/content-types'
*/
contentTypes.get = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: contentTypes.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Api\PlatformController::contentTypes
* @see app/Http/Controllers/Api/PlatformController.php:18
* @route '/api/content-types'
*/
contentTypes.head = (options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: contentTypes.url(options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\Api\PlatformController::contentTypes
* @see app/Http/Controllers/Api/PlatformController.php:18
* @route '/api/content-types'
*/
const contentTypesForm = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: contentTypes.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Api\PlatformController::contentTypes
* @see app/Http/Controllers/Api/PlatformController.php:18
* @route '/api/content-types'
*/
contentTypesForm.get = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: contentTypes.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Api\PlatformController::contentTypes
* @see app/Http/Controllers/Api/PlatformController.php:18
* @route '/api/content-types'
*/
contentTypesForm.head = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: contentTypes.url({
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'HEAD',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'get',
})

contentTypes.form = contentTypesForm

const PlatformController = { contentTypes }

export default PlatformController
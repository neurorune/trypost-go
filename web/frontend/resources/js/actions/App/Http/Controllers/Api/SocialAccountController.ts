import { queryParams, type RouteQueryOptions, type RouteDefinition, type RouteFormDefinition } from './../../../../../wayfinder'
/**
* @see \App\Http\Controllers\Api\SocialAccountController::index
* @see app/Http/Controllers/Api/SocialAccountController.php:13
* @route '/api/social-accounts'
*/
export const index = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: index.url(options),
    method: 'get',
})

index.definition = {
    methods: ["get","head"],
    url: '/api/social-accounts',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\Api\SocialAccountController::index
* @see app/Http/Controllers/Api/SocialAccountController.php:13
* @route '/api/social-accounts'
*/
index.url = (options?: RouteQueryOptions) => {
    return index.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\Api\SocialAccountController::index
* @see app/Http/Controllers/Api/SocialAccountController.php:13
* @route '/api/social-accounts'
*/
index.get = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: index.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Api\SocialAccountController::index
* @see app/Http/Controllers/Api/SocialAccountController.php:13
* @route '/api/social-accounts'
*/
index.head = (options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: index.url(options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\Api\SocialAccountController::index
* @see app/Http/Controllers/Api/SocialAccountController.php:13
* @route '/api/social-accounts'
*/
const indexForm = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: index.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Api\SocialAccountController::index
* @see app/Http/Controllers/Api/SocialAccountController.php:13
* @route '/api/social-accounts'
*/
indexForm.get = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: index.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Api\SocialAccountController::index
* @see app/Http/Controllers/Api/SocialAccountController.php:13
* @route '/api/social-accounts'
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

const SocialAccountController = { index }

export default SocialAccountController
import { queryParams, type RouteQueryOptions, type RouteDefinition, type RouteFormDefinition } from './../../../../../wayfinder'
/**
* @see \App\Http\Controllers\App\ComposerLiveDataController::__invoke
* @see app/Http/Controllers/App/ComposerLiveDataController.php:14
* @route '/posts/composer/live'
*/
const ComposerLiveDataController = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: ComposerLiveDataController.url(options),
    method: 'get',
})

ComposerLiveDataController.definition = {
    methods: ["get","head"],
    url: '/posts/composer/live',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\App\ComposerLiveDataController::__invoke
* @see app/Http/Controllers/App/ComposerLiveDataController.php:14
* @route '/posts/composer/live'
*/
ComposerLiveDataController.url = (options?: RouteQueryOptions) => {
    return ComposerLiveDataController.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\ComposerLiveDataController::__invoke
* @see app/Http/Controllers/App/ComposerLiveDataController.php:14
* @route '/posts/composer/live'
*/
ComposerLiveDataController.get = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: ComposerLiveDataController.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\ComposerLiveDataController::__invoke
* @see app/Http/Controllers/App/ComposerLiveDataController.php:14
* @route '/posts/composer/live'
*/
ComposerLiveDataController.head = (options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: ComposerLiveDataController.url(options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\App\ComposerLiveDataController::__invoke
* @see app/Http/Controllers/App/ComposerLiveDataController.php:14
* @route '/posts/composer/live'
*/
const ComposerLiveDataControllerForm = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: ComposerLiveDataController.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\ComposerLiveDataController::__invoke
* @see app/Http/Controllers/App/ComposerLiveDataController.php:14
* @route '/posts/composer/live'
*/
ComposerLiveDataControllerForm.get = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: ComposerLiveDataController.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\ComposerLiveDataController::__invoke
* @see app/Http/Controllers/App/ComposerLiveDataController.php:14
* @route '/posts/composer/live'
*/
ComposerLiveDataControllerForm.head = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: ComposerLiveDataController.url({
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'HEAD',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'get',
})

ComposerLiveDataController.form = ComposerLiveDataControllerForm

export default ComposerLiveDataController
import { queryParams, type RouteQueryOptions, type RouteDefinition, type RouteFormDefinition } from './../../../../wayfinder'
import designs from './designs'
import returns from './returns'
/**
* @see \App\Http\Controllers\App\CanvaController::callback
* @see app/Http/Controllers/App/CanvaController.php:118
* @route '/integrations/canva/callback'
*/
export const callback = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: callback.url(options),
    method: 'get',
})

callback.definition = {
    methods: ["get","head"],
    url: '/integrations/canva/callback',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\App\CanvaController::callback
* @see app/Http/Controllers/App/CanvaController.php:118
* @route '/integrations/canva/callback'
*/
callback.url = (options?: RouteQueryOptions) => {
    return callback.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\CanvaController::callback
* @see app/Http/Controllers/App/CanvaController.php:118
* @route '/integrations/canva/callback'
*/
callback.get = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: callback.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\CanvaController::callback
* @see app/Http/Controllers/App/CanvaController.php:118
* @route '/integrations/canva/callback'
*/
callback.head = (options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: callback.url(options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\App\CanvaController::callback
* @see app/Http/Controllers/App/CanvaController.php:118
* @route '/integrations/canva/callback'
*/
const callbackForm = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: callback.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\CanvaController::callback
* @see app/Http/Controllers/App/CanvaController.php:118
* @route '/integrations/canva/callback'
*/
callbackForm.get = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: callback.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\CanvaController::callback
* @see app/Http/Controllers/App/CanvaController.php:118
* @route '/integrations/canva/callback'
*/
callbackForm.head = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: callback.url({
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'HEAD',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'get',
})

callback.form = callbackForm

/**
* @see \App\Http\Controllers\App\CanvaController::returnMethod
* @see app/Http/Controllers/App/CanvaController.php:162
* @route '/integrations/canva/return'
*/
export const returnMethod = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: returnMethod.url(options),
    method: 'get',
})

returnMethod.definition = {
    methods: ["get","head"],
    url: '/integrations/canva/return',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\App\CanvaController::returnMethod
* @see app/Http/Controllers/App/CanvaController.php:162
* @route '/integrations/canva/return'
*/
returnMethod.url = (options?: RouteQueryOptions) => {
    return returnMethod.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\CanvaController::returnMethod
* @see app/Http/Controllers/App/CanvaController.php:162
* @route '/integrations/canva/return'
*/
returnMethod.get = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: returnMethod.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\CanvaController::returnMethod
* @see app/Http/Controllers/App/CanvaController.php:162
* @route '/integrations/canva/return'
*/
returnMethod.head = (options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: returnMethod.url(options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\App\CanvaController::returnMethod
* @see app/Http/Controllers/App/CanvaController.php:162
* @route '/integrations/canva/return'
*/
const returnMethodForm = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: returnMethod.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\CanvaController::returnMethod
* @see app/Http/Controllers/App/CanvaController.php:162
* @route '/integrations/canva/return'
*/
returnMethodForm.get = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: returnMethod.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\CanvaController::returnMethod
* @see app/Http/Controllers/App/CanvaController.php:162
* @route '/integrations/canva/return'
*/
returnMethodForm.head = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: returnMethod.url({
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'HEAD',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'get',
})

returnMethod.form = returnMethodForm

const canva = {
    designs: Object.assign(designs, designs),
    callback: Object.assign(callback, callback),
    return: Object.assign(returnMethod, returnMethod),
    returns: Object.assign(returns, returns),
}

export default canva
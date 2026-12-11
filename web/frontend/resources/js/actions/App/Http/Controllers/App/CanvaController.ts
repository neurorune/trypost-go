import { queryParams, type RouteQueryOptions, type RouteDefinition, type RouteFormDefinition, applyUrlDefaults } from './../../../../../wayfinder'
/**
* @see \App\Http\Controllers\App\CanvaController::createDesign
* @see app/Http/Controllers/App/CanvaController.php:72
* @route '/integrations/canva/designs/create'
*/
export const createDesign = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: createDesign.url(options),
    method: 'get',
})

createDesign.definition = {
    methods: ["get","head"],
    url: '/integrations/canva/designs/create',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\App\CanvaController::createDesign
* @see app/Http/Controllers/App/CanvaController.php:72
* @route '/integrations/canva/designs/create'
*/
createDesign.url = (options?: RouteQueryOptions) => {
    return createDesign.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\CanvaController::createDesign
* @see app/Http/Controllers/App/CanvaController.php:72
* @route '/integrations/canva/designs/create'
*/
createDesign.get = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: createDesign.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\CanvaController::createDesign
* @see app/Http/Controllers/App/CanvaController.php:72
* @route '/integrations/canva/designs/create'
*/
createDesign.head = (options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: createDesign.url(options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\App\CanvaController::createDesign
* @see app/Http/Controllers/App/CanvaController.php:72
* @route '/integrations/canva/designs/create'
*/
const createDesignForm = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: createDesign.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\CanvaController::createDesign
* @see app/Http/Controllers/App/CanvaController.php:72
* @route '/integrations/canva/designs/create'
*/
createDesignForm.get = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: createDesign.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\CanvaController::createDesign
* @see app/Http/Controllers/App/CanvaController.php:72
* @route '/integrations/canva/designs/create'
*/
createDesignForm.head = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: createDesign.url({
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'HEAD',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'get',
})

createDesign.form = createDesignForm

/**
* @see \App\Http\Controllers\App\CanvaController::editDesign
* @see app/Http/Controllers/App/CanvaController.php:97
* @route '/integrations/canva/designs/edit'
*/
export const editDesign = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: editDesign.url(options),
    method: 'get',
})

editDesign.definition = {
    methods: ["get","head"],
    url: '/integrations/canva/designs/edit',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\App\CanvaController::editDesign
* @see app/Http/Controllers/App/CanvaController.php:97
* @route '/integrations/canva/designs/edit'
*/
editDesign.url = (options?: RouteQueryOptions) => {
    return editDesign.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\CanvaController::editDesign
* @see app/Http/Controllers/App/CanvaController.php:97
* @route '/integrations/canva/designs/edit'
*/
editDesign.get = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: editDesign.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\CanvaController::editDesign
* @see app/Http/Controllers/App/CanvaController.php:97
* @route '/integrations/canva/designs/edit'
*/
editDesign.head = (options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: editDesign.url(options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\App\CanvaController::editDesign
* @see app/Http/Controllers/App/CanvaController.php:97
* @route '/integrations/canva/designs/edit'
*/
const editDesignForm = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: editDesign.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\CanvaController::editDesign
* @see app/Http/Controllers/App/CanvaController.php:97
* @route '/integrations/canva/designs/edit'
*/
editDesignForm.get = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: editDesign.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\CanvaController::editDesign
* @see app/Http/Controllers/App/CanvaController.php:97
* @route '/integrations/canva/designs/edit'
*/
editDesignForm.head = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: editDesign.url({
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'HEAD',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'get',
})

editDesign.form = editDesignForm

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

/**
* @see \App\Http\Controllers\App\CanvaController::showReturn
* @see app/Http/Controllers/App/CanvaController.php:218
* @route '/integrations/canva/returns/{nonce}'
*/
export const showReturn = (args: { nonce: string | number } | [nonce: string | number ] | string | number, options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: showReturn.url(args, options),
    method: 'get',
})

showReturn.definition = {
    methods: ["get","head"],
    url: '/integrations/canva/returns/{nonce}',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\App\CanvaController::showReturn
* @see app/Http/Controllers/App/CanvaController.php:218
* @route '/integrations/canva/returns/{nonce}'
*/
showReturn.url = (args: { nonce: string | number } | [nonce: string | number ] | string | number, options?: RouteQueryOptions) => {
    if (typeof args === 'string' || typeof args === 'number') {
        args = { nonce: args }
    }

    if (Array.isArray(args)) {
        args = {
            nonce: args[0],
        }
    }

    args = applyUrlDefaults(args)

    const parsedArgs = {
        nonce: args.nonce,
    }

    return showReturn.definition.url
            .replace('{nonce}', parsedArgs.nonce.toString())
            .replace(/\/+$/, '') + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\CanvaController::showReturn
* @see app/Http/Controllers/App/CanvaController.php:218
* @route '/integrations/canva/returns/{nonce}'
*/
showReturn.get = (args: { nonce: string | number } | [nonce: string | number ] | string | number, options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: showReturn.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\CanvaController::showReturn
* @see app/Http/Controllers/App/CanvaController.php:218
* @route '/integrations/canva/returns/{nonce}'
*/
showReturn.head = (args: { nonce: string | number } | [nonce: string | number ] | string | number, options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: showReturn.url(args, options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\App\CanvaController::showReturn
* @see app/Http/Controllers/App/CanvaController.php:218
* @route '/integrations/canva/returns/{nonce}'
*/
const showReturnForm = (args: { nonce: string | number } | [nonce: string | number ] | string | number, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: showReturn.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\CanvaController::showReturn
* @see app/Http/Controllers/App/CanvaController.php:218
* @route '/integrations/canva/returns/{nonce}'
*/
showReturnForm.get = (args: { nonce: string | number } | [nonce: string | number ] | string | number, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: showReturn.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\CanvaController::showReturn
* @see app/Http/Controllers/App/CanvaController.php:218
* @route '/integrations/canva/returns/{nonce}'
*/
showReturnForm.head = (args: { nonce: string | number } | [nonce: string | number ] | string | number, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: showReturn.url(args, {
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'HEAD',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'get',
})

showReturn.form = showReturnForm

const CanvaController = { createDesign, editDesign, callback, returnMethod, showReturn, return: returnMethod }

export default CanvaController
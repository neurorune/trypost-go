import { queryParams, type RouteQueryOptions, type RouteDefinition, type RouteFormDefinition, applyUrlDefaults } from './../../../../../wayfinder'
/**
* @see \App\Http\Controllers\App\ComposerAccountDataController::show
* @see app/Http/Controllers/App/ComposerAccountDataController.php:21
* @route '/posts/composer/accounts/{account}'
*/
export const show = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: show.url(args, options),
    method: 'get',
})

show.definition = {
    methods: ["get","head"],
    url: '/posts/composer/accounts/{account}',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\App\ComposerAccountDataController::show
* @see app/Http/Controllers/App/ComposerAccountDataController.php:21
* @route '/posts/composer/accounts/{account}'
*/
show.url = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions) => {
    if (typeof args === 'string' || typeof args === 'number') {
        args = { account: args }
    }

    if (typeof args === 'object' && !Array.isArray(args) && 'id' in args) {
        args = { account: args.id }
    }

    if (Array.isArray(args)) {
        args = {
            account: args[0],
        }
    }

    args = applyUrlDefaults(args)

    const parsedArgs = {
        account: typeof args.account === 'object'
        ? args.account.id
        : args.account,
    }

    return show.definition.url
            .replace('{account}', parsedArgs.account.toString())
            .replace(/\/+$/, '') + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\ComposerAccountDataController::show
* @see app/Http/Controllers/App/ComposerAccountDataController.php:21
* @route '/posts/composer/accounts/{account}'
*/
show.get = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: show.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\ComposerAccountDataController::show
* @see app/Http/Controllers/App/ComposerAccountDataController.php:21
* @route '/posts/composer/accounts/{account}'
*/
show.head = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: show.url(args, options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\App\ComposerAccountDataController::show
* @see app/Http/Controllers/App/ComposerAccountDataController.php:21
* @route '/posts/composer/accounts/{account}'
*/
const showForm = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: show.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\ComposerAccountDataController::show
* @see app/Http/Controllers/App/ComposerAccountDataController.php:21
* @route '/posts/composer/accounts/{account}'
*/
showForm.get = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: show.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\ComposerAccountDataController::show
* @see app/Http/Controllers/App/ComposerAccountDataController.php:21
* @route '/posts/composer/accounts/{account}'
*/
showForm.head = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: show.url(args, {
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'HEAD',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'get',
})

show.form = showForm

/**
* @see \App\Http\Controllers\App\ComposerAccountDataController::takenSlots
* @see app/Http/Controllers/App/ComposerAccountDataController.php:34
* @route '/posts/composer/accounts/{account}/taken-slots'
*/
export const takenSlots = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: takenSlots.url(args, options),
    method: 'get',
})

takenSlots.definition = {
    methods: ["get","head"],
    url: '/posts/composer/accounts/{account}/taken-slots',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\App\ComposerAccountDataController::takenSlots
* @see app/Http/Controllers/App/ComposerAccountDataController.php:34
* @route '/posts/composer/accounts/{account}/taken-slots'
*/
takenSlots.url = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions) => {
    if (typeof args === 'string' || typeof args === 'number') {
        args = { account: args }
    }

    if (typeof args === 'object' && !Array.isArray(args) && 'id' in args) {
        args = { account: args.id }
    }

    if (Array.isArray(args)) {
        args = {
            account: args[0],
        }
    }

    args = applyUrlDefaults(args)

    const parsedArgs = {
        account: typeof args.account === 'object'
        ? args.account.id
        : args.account,
    }

    return takenSlots.definition.url
            .replace('{account}', parsedArgs.account.toString())
            .replace(/\/+$/, '') + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\ComposerAccountDataController::takenSlots
* @see app/Http/Controllers/App/ComposerAccountDataController.php:34
* @route '/posts/composer/accounts/{account}/taken-slots'
*/
takenSlots.get = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: takenSlots.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\ComposerAccountDataController::takenSlots
* @see app/Http/Controllers/App/ComposerAccountDataController.php:34
* @route '/posts/composer/accounts/{account}/taken-slots'
*/
takenSlots.head = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: takenSlots.url(args, options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\App\ComposerAccountDataController::takenSlots
* @see app/Http/Controllers/App/ComposerAccountDataController.php:34
* @route '/posts/composer/accounts/{account}/taken-slots'
*/
const takenSlotsForm = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: takenSlots.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\ComposerAccountDataController::takenSlots
* @see app/Http/Controllers/App/ComposerAccountDataController.php:34
* @route '/posts/composer/accounts/{account}/taken-slots'
*/
takenSlotsForm.get = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: takenSlots.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\ComposerAccountDataController::takenSlots
* @see app/Http/Controllers/App/ComposerAccountDataController.php:34
* @route '/posts/composer/accounts/{account}/taken-slots'
*/
takenSlotsForm.head = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: takenSlots.url(args, {
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'HEAD',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'get',
})

takenSlots.form = takenSlotsForm

const ComposerAccountDataController = { show, takenSlots }

export default ComposerAccountDataController
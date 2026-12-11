import { queryParams, type RouteQueryOptions, type RouteDefinition, type RouteFormDefinition, applyUrlDefaults } from './../../../../wayfinder'
/**
* @see \App\Http\Controllers\App\ComposerLiveDataController::__invoke
* @see app/Http/Controllers/App/ComposerLiveDataController.php:14
* @route '/posts/composer/live'
*/
export const live = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: live.url(options),
    method: 'get',
})

live.definition = {
    methods: ["get","head"],
    url: '/posts/composer/live',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\App\ComposerLiveDataController::__invoke
* @see app/Http/Controllers/App/ComposerLiveDataController.php:14
* @route '/posts/composer/live'
*/
live.url = (options?: RouteQueryOptions) => {
    return live.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\ComposerLiveDataController::__invoke
* @see app/Http/Controllers/App/ComposerLiveDataController.php:14
* @route '/posts/composer/live'
*/
live.get = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: live.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\ComposerLiveDataController::__invoke
* @see app/Http/Controllers/App/ComposerLiveDataController.php:14
* @route '/posts/composer/live'
*/
live.head = (options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: live.url(options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\App\ComposerLiveDataController::__invoke
* @see app/Http/Controllers/App/ComposerLiveDataController.php:14
* @route '/posts/composer/live'
*/
const liveForm = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: live.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\ComposerLiveDataController::__invoke
* @see app/Http/Controllers/App/ComposerLiveDataController.php:14
* @route '/posts/composer/live'
*/
liveForm.get = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: live.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\ComposerLiveDataController::__invoke
* @see app/Http/Controllers/App/ComposerLiveDataController.php:14
* @route '/posts/composer/live'
*/
liveForm.head = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: live.url({
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'HEAD',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'get',
})

live.form = liveForm

/**
* @see \App\Http\Controllers\App\ComposerAccountDataController::account
* @see app/Http/Controllers/App/ComposerAccountDataController.php:21
* @route '/posts/composer/accounts/{account}'
*/
export const account = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: account.url(args, options),
    method: 'get',
})

account.definition = {
    methods: ["get","head"],
    url: '/posts/composer/accounts/{account}',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\App\ComposerAccountDataController::account
* @see app/Http/Controllers/App/ComposerAccountDataController.php:21
* @route '/posts/composer/accounts/{account}'
*/
account.url = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions) => {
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

    return account.definition.url
            .replace('{account}', parsedArgs.account.toString())
            .replace(/\/+$/, '') + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\ComposerAccountDataController::account
* @see app/Http/Controllers/App/ComposerAccountDataController.php:21
* @route '/posts/composer/accounts/{account}'
*/
account.get = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: account.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\ComposerAccountDataController::account
* @see app/Http/Controllers/App/ComposerAccountDataController.php:21
* @route '/posts/composer/accounts/{account}'
*/
account.head = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: account.url(args, options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\App\ComposerAccountDataController::account
* @see app/Http/Controllers/App/ComposerAccountDataController.php:21
* @route '/posts/composer/accounts/{account}'
*/
const accountForm = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: account.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\ComposerAccountDataController::account
* @see app/Http/Controllers/App/ComposerAccountDataController.php:21
* @route '/posts/composer/accounts/{account}'
*/
accountForm.get = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: account.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\ComposerAccountDataController::account
* @see app/Http/Controllers/App/ComposerAccountDataController.php:21
* @route '/posts/composer/accounts/{account}'
*/
accountForm.head = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: account.url(args, {
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'HEAD',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'get',
})

account.form = accountForm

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

const composer = {
    live: Object.assign(live, live),
    account: Object.assign(account, account),
    takenSlots: Object.assign(takenSlots, takenSlots),
}

export default composer
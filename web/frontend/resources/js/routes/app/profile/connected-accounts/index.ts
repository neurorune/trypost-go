import { queryParams, type RouteQueryOptions, type RouteDefinition, type RouteFormDefinition, applyUrlDefaults } from './../../../../wayfinder'
/**
* @see \App\Http\Controllers\App\Settings\ConnectedAccountController::connect
* @see app/Http/Controllers/App/Settings/ConnectedAccountController.php:15
* @route '/settings/profile/connected-accounts/{provider}/connect'
*/
export const connect = (args: { provider: string | number } | [provider: string | number ] | string | number, options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: connect.url(args, options),
    method: 'get',
})

connect.definition = {
    methods: ["get","head"],
    url: '/settings/profile/connected-accounts/{provider}/connect',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\App\Settings\ConnectedAccountController::connect
* @see app/Http/Controllers/App/Settings/ConnectedAccountController.php:15
* @route '/settings/profile/connected-accounts/{provider}/connect'
*/
connect.url = (args: { provider: string | number } | [provider: string | number ] | string | number, options?: RouteQueryOptions) => {
    if (typeof args === 'string' || typeof args === 'number') {
        args = { provider: args }
    }

    if (Array.isArray(args)) {
        args = {
            provider: args[0],
        }
    }

    args = applyUrlDefaults(args)

    const parsedArgs = {
        provider: args.provider,
    }

    return connect.definition.url
            .replace('{provider}', parsedArgs.provider.toString())
            .replace(/\/+$/, '') + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\Settings\ConnectedAccountController::connect
* @see app/Http/Controllers/App/Settings/ConnectedAccountController.php:15
* @route '/settings/profile/connected-accounts/{provider}/connect'
*/
connect.get = (args: { provider: string | number } | [provider: string | number ] | string | number, options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: connect.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\Settings\ConnectedAccountController::connect
* @see app/Http/Controllers/App/Settings/ConnectedAccountController.php:15
* @route '/settings/profile/connected-accounts/{provider}/connect'
*/
connect.head = (args: { provider: string | number } | [provider: string | number ] | string | number, options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: connect.url(args, options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\App\Settings\ConnectedAccountController::connect
* @see app/Http/Controllers/App/Settings/ConnectedAccountController.php:15
* @route '/settings/profile/connected-accounts/{provider}/connect'
*/
const connectForm = (args: { provider: string | number } | [provider: string | number ] | string | number, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: connect.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\Settings\ConnectedAccountController::connect
* @see app/Http/Controllers/App/Settings/ConnectedAccountController.php:15
* @route '/settings/profile/connected-accounts/{provider}/connect'
*/
connectForm.get = (args: { provider: string | number } | [provider: string | number ] | string | number, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: connect.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\Settings\ConnectedAccountController::connect
* @see app/Http/Controllers/App/Settings/ConnectedAccountController.php:15
* @route '/settings/profile/connected-accounts/{provider}/connect'
*/
connectForm.head = (args: { provider: string | number } | [provider: string | number ] | string | number, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: connect.url(args, {
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'HEAD',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'get',
})

connect.form = connectForm

/**
* @see \App\Http\Controllers\App\Settings\ConnectedAccountController::destroy
* @see app/Http/Controllers/App/Settings/ConnectedAccountController.php:27
* @route '/settings/profile/connected-accounts/{provider}'
*/
export const destroy = (args: { provider: string | number } | [provider: string | number ] | string | number, options?: RouteQueryOptions): RouteDefinition<'delete'> => ({
    url: destroy.url(args, options),
    method: 'delete',
})

destroy.definition = {
    methods: ["delete"],
    url: '/settings/profile/connected-accounts/{provider}',
} satisfies RouteDefinition<["delete"]>

/**
* @see \App\Http\Controllers\App\Settings\ConnectedAccountController::destroy
* @see app/Http/Controllers/App/Settings/ConnectedAccountController.php:27
* @route '/settings/profile/connected-accounts/{provider}'
*/
destroy.url = (args: { provider: string | number } | [provider: string | number ] | string | number, options?: RouteQueryOptions) => {
    if (typeof args === 'string' || typeof args === 'number') {
        args = { provider: args }
    }

    if (Array.isArray(args)) {
        args = {
            provider: args[0],
        }
    }

    args = applyUrlDefaults(args)

    const parsedArgs = {
        provider: args.provider,
    }

    return destroy.definition.url
            .replace('{provider}', parsedArgs.provider.toString())
            .replace(/\/+$/, '') + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\Settings\ConnectedAccountController::destroy
* @see app/Http/Controllers/App/Settings/ConnectedAccountController.php:27
* @route '/settings/profile/connected-accounts/{provider}'
*/
destroy.delete = (args: { provider: string | number } | [provider: string | number ] | string | number, options?: RouteQueryOptions): RouteDefinition<'delete'> => ({
    url: destroy.url(args, options),
    method: 'delete',
})

/**
* @see \App\Http\Controllers\App\Settings\ConnectedAccountController::destroy
* @see app/Http/Controllers/App/Settings/ConnectedAccountController.php:27
* @route '/settings/profile/connected-accounts/{provider}'
*/
const destroyForm = (args: { provider: string | number } | [provider: string | number ] | string | number, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: destroy.url(args, {
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'DELETE',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\Settings\ConnectedAccountController::destroy
* @see app/Http/Controllers/App/Settings/ConnectedAccountController.php:27
* @route '/settings/profile/connected-accounts/{provider}'
*/
destroyForm.delete = (args: { provider: string | number } | [provider: string | number ] | string | number, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: destroy.url(args, {
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'DELETE',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'post',
})

destroy.form = destroyForm

const connectedAccounts = {
    connect: Object.assign(connect, connect),
    destroy: Object.assign(destroy, destroy),
}

export default connectedAccounts
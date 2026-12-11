import { queryParams, type RouteQueryOptions, type RouteDefinition, type RouteFormDefinition, applyUrlDefaults } from './../../../wayfinder'
import prompt from './prompt'
/**
* @see \App\Http\Controllers\App\McpSettingsController::index
* @see app/Http/Controllers/App/McpSettingsController.php:16
* @route '/settings/workspace/mcp'
*/
export const index = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: index.url(options),
    method: 'get',
})

index.definition = {
    methods: ["get","head"],
    url: '/settings/workspace/mcp',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\App\McpSettingsController::index
* @see app/Http/Controllers/App/McpSettingsController.php:16
* @route '/settings/workspace/mcp'
*/
index.url = (options?: RouteQueryOptions) => {
    return index.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\McpSettingsController::index
* @see app/Http/Controllers/App/McpSettingsController.php:16
* @route '/settings/workspace/mcp'
*/
index.get = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: index.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\McpSettingsController::index
* @see app/Http/Controllers/App/McpSettingsController.php:16
* @route '/settings/workspace/mcp'
*/
index.head = (options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: index.url(options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\App\McpSettingsController::index
* @see app/Http/Controllers/App/McpSettingsController.php:16
* @route '/settings/workspace/mcp'
*/
const indexForm = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: index.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\McpSettingsController::index
* @see app/Http/Controllers/App/McpSettingsController.php:16
* @route '/settings/workspace/mcp'
*/
indexForm.get = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: index.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\McpSettingsController::index
* @see app/Http/Controllers/App/McpSettingsController.php:16
* @route '/settings/workspace/mcp'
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

/**
* @see \App\Http\Controllers\App\McpSettingsController::disconnect
* @see app/Http/Controllers/App/McpSettingsController.php:29
* @route '/settings/workspace/mcp/{client}'
*/
export const disconnect = (args: { client: string | number } | [client: string | number ] | string | number, options?: RouteQueryOptions): RouteDefinition<'delete'> => ({
    url: disconnect.url(args, options),
    method: 'delete',
})

disconnect.definition = {
    methods: ["delete"],
    url: '/settings/workspace/mcp/{client}',
} satisfies RouteDefinition<["delete"]>

/**
* @see \App\Http\Controllers\App\McpSettingsController::disconnect
* @see app/Http/Controllers/App/McpSettingsController.php:29
* @route '/settings/workspace/mcp/{client}'
*/
disconnect.url = (args: { client: string | number } | [client: string | number ] | string | number, options?: RouteQueryOptions) => {
    if (typeof args === 'string' || typeof args === 'number') {
        args = { client: args }
    }

    if (Array.isArray(args)) {
        args = {
            client: args[0],
        }
    }

    args = applyUrlDefaults(args)

    const parsedArgs = {
        client: args.client,
    }

    return disconnect.definition.url
            .replace('{client}', parsedArgs.client.toString())
            .replace(/\/+$/, '') + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\McpSettingsController::disconnect
* @see app/Http/Controllers/App/McpSettingsController.php:29
* @route '/settings/workspace/mcp/{client}'
*/
disconnect.delete = (args: { client: string | number } | [client: string | number ] | string | number, options?: RouteQueryOptions): RouteDefinition<'delete'> => ({
    url: disconnect.url(args, options),
    method: 'delete',
})

/**
* @see \App\Http\Controllers\App\McpSettingsController::disconnect
* @see app/Http/Controllers/App/McpSettingsController.php:29
* @route '/settings/workspace/mcp/{client}'
*/
const disconnectForm = (args: { client: string | number } | [client: string | number ] | string | number, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: disconnect.url(args, {
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'DELETE',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\McpSettingsController::disconnect
* @see app/Http/Controllers/App/McpSettingsController.php:29
* @route '/settings/workspace/mcp/{client}'
*/
disconnectForm.delete = (args: { client: string | number } | [client: string | number ] | string | number, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: disconnect.url(args, {
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'DELETE',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'post',
})

disconnect.form = disconnectForm

const mcp = {
    index: Object.assign(index, index),
    disconnect: Object.assign(disconnect, disconnect),
    prompt: Object.assign(prompt, prompt),
}

export default mcp
import { queryParams, type RouteQueryOptions, type RouteDefinition, type RouteFormDefinition } from './../../../../wayfinder'
/**
* @see \App\Http\Controllers\App\McpPromptController::show
* @see app/Http/Controllers/App/McpPromptController.php:25
* @route '/settings/workspace/mcp/prompt'
*/
export const show = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: show.url(options),
    method: 'get',
})

show.definition = {
    methods: ["get","head"],
    url: '/settings/workspace/mcp/prompt',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\App\McpPromptController::show
* @see app/Http/Controllers/App/McpPromptController.php:25
* @route '/settings/workspace/mcp/prompt'
*/
show.url = (options?: RouteQueryOptions) => {
    return show.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\McpPromptController::show
* @see app/Http/Controllers/App/McpPromptController.php:25
* @route '/settings/workspace/mcp/prompt'
*/
show.get = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: show.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\McpPromptController::show
* @see app/Http/Controllers/App/McpPromptController.php:25
* @route '/settings/workspace/mcp/prompt'
*/
show.head = (options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: show.url(options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\App\McpPromptController::show
* @see app/Http/Controllers/App/McpPromptController.php:25
* @route '/settings/workspace/mcp/prompt'
*/
const showForm = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: show.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\McpPromptController::show
* @see app/Http/Controllers/App/McpPromptController.php:25
* @route '/settings/workspace/mcp/prompt'
*/
showForm.get = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: show.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\McpPromptController::show
* @see app/Http/Controllers/App/McpPromptController.php:25
* @route '/settings/workspace/mcp/prompt'
*/
showForm.head = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: show.url({
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'HEAD',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'get',
})

show.form = showForm

/**
* @see \App\Http\Controllers\App\McpPromptController::store
* @see app/Http/Controllers/App/McpPromptController.php:42
* @route '/settings/workspace/mcp/prompt'
*/
export const store = (options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: store.url(options),
    method: 'post',
})

store.definition = {
    methods: ["post"],
    url: '/settings/workspace/mcp/prompt',
} satisfies RouteDefinition<["post"]>

/**
* @see \App\Http\Controllers\App\McpPromptController::store
* @see app/Http/Controllers/App/McpPromptController.php:42
* @route '/settings/workspace/mcp/prompt'
*/
store.url = (options?: RouteQueryOptions) => {
    return store.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\McpPromptController::store
* @see app/Http/Controllers/App/McpPromptController.php:42
* @route '/settings/workspace/mcp/prompt'
*/
store.post = (options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: store.url(options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\McpPromptController::store
* @see app/Http/Controllers/App/McpPromptController.php:42
* @route '/settings/workspace/mcp/prompt'
*/
const storeForm = (options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: store.url(options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\McpPromptController::store
* @see app/Http/Controllers/App/McpPromptController.php:42
* @route '/settings/workspace/mcp/prompt'
*/
storeForm.post = (options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: store.url(options),
    method: 'post',
})

store.form = storeForm

const prompt = {
    show: Object.assign(show, show),
    store: Object.assign(store, store),
}

export default prompt
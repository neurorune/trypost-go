import { queryParams, type RouteQueryOptions, type RouteDefinition, type RouteFormDefinition, applyUrlDefaults } from './../../../wayfinder'
/**
* @see \App\Http\Controllers\App\ApiKeyController::index
* @see app/Http/Controllers/App/ApiKeyController.php:20
* @route '/settings/workspace/api-keys'
*/
export const index = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: index.url(options),
    method: 'get',
})

index.definition = {
    methods: ["get","head"],
    url: '/settings/workspace/api-keys',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\App\ApiKeyController::index
* @see app/Http/Controllers/App/ApiKeyController.php:20
* @route '/settings/workspace/api-keys'
*/
index.url = (options?: RouteQueryOptions) => {
    return index.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\ApiKeyController::index
* @see app/Http/Controllers/App/ApiKeyController.php:20
* @route '/settings/workspace/api-keys'
*/
index.get = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: index.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\ApiKeyController::index
* @see app/Http/Controllers/App/ApiKeyController.php:20
* @route '/settings/workspace/api-keys'
*/
index.head = (options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: index.url(options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\App\ApiKeyController::index
* @see app/Http/Controllers/App/ApiKeyController.php:20
* @route '/settings/workspace/api-keys'
*/
const indexForm = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: index.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\ApiKeyController::index
* @see app/Http/Controllers/App/ApiKeyController.php:20
* @route '/settings/workspace/api-keys'
*/
indexForm.get = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: index.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\ApiKeyController::index
* @see app/Http/Controllers/App/ApiKeyController.php:20
* @route '/settings/workspace/api-keys'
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
* @see \App\Http\Controllers\App\ApiKeyController::store
* @see app/Http/Controllers/App/ApiKeyController.php:47
* @route '/settings/workspace/api-keys'
*/
export const store = (options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: store.url(options),
    method: 'post',
})

store.definition = {
    methods: ["post"],
    url: '/settings/workspace/api-keys',
} satisfies RouteDefinition<["post"]>

/**
* @see \App\Http\Controllers\App\ApiKeyController::store
* @see app/Http/Controllers/App/ApiKeyController.php:47
* @route '/settings/workspace/api-keys'
*/
store.url = (options?: RouteQueryOptions) => {
    return store.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\ApiKeyController::store
* @see app/Http/Controllers/App/ApiKeyController.php:47
* @route '/settings/workspace/api-keys'
*/
store.post = (options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: store.url(options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\ApiKeyController::store
* @see app/Http/Controllers/App/ApiKeyController.php:47
* @route '/settings/workspace/api-keys'
*/
const storeForm = (options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: store.url(options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\ApiKeyController::store
* @see app/Http/Controllers/App/ApiKeyController.php:47
* @route '/settings/workspace/api-keys'
*/
storeForm.post = (options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: store.url(options),
    method: 'post',
})

store.form = storeForm

/**
* @see \App\Http\Controllers\App\ApiKeyController::regenerate
* @see app/Http/Controllers/App/ApiKeyController.php:62
* @route '/settings/workspace/api-keys/{tokenId}/regenerate'
*/
export const regenerate = (args: { tokenId: string | number } | [tokenId: string | number ] | string | number, options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: regenerate.url(args, options),
    method: 'post',
})

regenerate.definition = {
    methods: ["post"],
    url: '/settings/workspace/api-keys/{tokenId}/regenerate',
} satisfies RouteDefinition<["post"]>

/**
* @see \App\Http\Controllers\App\ApiKeyController::regenerate
* @see app/Http/Controllers/App/ApiKeyController.php:62
* @route '/settings/workspace/api-keys/{tokenId}/regenerate'
*/
regenerate.url = (args: { tokenId: string | number } | [tokenId: string | number ] | string | number, options?: RouteQueryOptions) => {
    if (typeof args === 'string' || typeof args === 'number') {
        args = { tokenId: args }
    }

    if (Array.isArray(args)) {
        args = {
            tokenId: args[0],
        }
    }

    args = applyUrlDefaults(args)

    const parsedArgs = {
        tokenId: args.tokenId,
    }

    return regenerate.definition.url
            .replace('{tokenId}', parsedArgs.tokenId.toString())
            .replace(/\/+$/, '') + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\ApiKeyController::regenerate
* @see app/Http/Controllers/App/ApiKeyController.php:62
* @route '/settings/workspace/api-keys/{tokenId}/regenerate'
*/
regenerate.post = (args: { tokenId: string | number } | [tokenId: string | number ] | string | number, options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: regenerate.url(args, options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\ApiKeyController::regenerate
* @see app/Http/Controllers/App/ApiKeyController.php:62
* @route '/settings/workspace/api-keys/{tokenId}/regenerate'
*/
const regenerateForm = (args: { tokenId: string | number } | [tokenId: string | number ] | string | number, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: regenerate.url(args, options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\ApiKeyController::regenerate
* @see app/Http/Controllers/App/ApiKeyController.php:62
* @route '/settings/workspace/api-keys/{tokenId}/regenerate'
*/
regenerateForm.post = (args: { tokenId: string | number } | [tokenId: string | number ] | string | number, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: regenerate.url(args, options),
    method: 'post',
})

regenerate.form = regenerateForm

/**
* @see \App\Http\Controllers\App\ApiKeyController::destroy
* @see app/Http/Controllers/App/ApiKeyController.php:77
* @route '/settings/workspace/api-keys/{tokenId}'
*/
export const destroy = (args: { tokenId: string | number } | [tokenId: string | number ] | string | number, options?: RouteQueryOptions): RouteDefinition<'delete'> => ({
    url: destroy.url(args, options),
    method: 'delete',
})

destroy.definition = {
    methods: ["delete"],
    url: '/settings/workspace/api-keys/{tokenId}',
} satisfies RouteDefinition<["delete"]>

/**
* @see \App\Http\Controllers\App\ApiKeyController::destroy
* @see app/Http/Controllers/App/ApiKeyController.php:77
* @route '/settings/workspace/api-keys/{tokenId}'
*/
destroy.url = (args: { tokenId: string | number } | [tokenId: string | number ] | string | number, options?: RouteQueryOptions) => {
    if (typeof args === 'string' || typeof args === 'number') {
        args = { tokenId: args }
    }

    if (Array.isArray(args)) {
        args = {
            tokenId: args[0],
        }
    }

    args = applyUrlDefaults(args)

    const parsedArgs = {
        tokenId: args.tokenId,
    }

    return destroy.definition.url
            .replace('{tokenId}', parsedArgs.tokenId.toString())
            .replace(/\/+$/, '') + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\ApiKeyController::destroy
* @see app/Http/Controllers/App/ApiKeyController.php:77
* @route '/settings/workspace/api-keys/{tokenId}'
*/
destroy.delete = (args: { tokenId: string | number } | [tokenId: string | number ] | string | number, options?: RouteQueryOptions): RouteDefinition<'delete'> => ({
    url: destroy.url(args, options),
    method: 'delete',
})

/**
* @see \App\Http\Controllers\App\ApiKeyController::destroy
* @see app/Http/Controllers/App/ApiKeyController.php:77
* @route '/settings/workspace/api-keys/{tokenId}'
*/
const destroyForm = (args: { tokenId: string | number } | [tokenId: string | number ] | string | number, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: destroy.url(args, {
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'DELETE',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\ApiKeyController::destroy
* @see app/Http/Controllers/App/ApiKeyController.php:77
* @route '/settings/workspace/api-keys/{tokenId}'
*/
destroyForm.delete = (args: { tokenId: string | number } | [tokenId: string | number ] | string | number, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: destroy.url(args, {
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'DELETE',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'post',
})

destroy.form = destroyForm

const apiKeys = {
    index: Object.assign(index, index),
    store: Object.assign(store, store),
    regenerate: Object.assign(regenerate, regenerate),
    destroy: Object.assign(destroy, destroy),
}

export default apiKeys
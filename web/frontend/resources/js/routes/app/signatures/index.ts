import { queryParams, type RouteQueryOptions, type RouteDefinition, type RouteFormDefinition, applyUrlDefaults } from './../../../wayfinder'
/**
* @see \App\Http\Controllers\App\WorkspaceSignatureController::index
* @see app/Http/Controllers/App/WorkspaceSignatureController.php:23
* @route '/settings/workspace/signatures'
*/
export const index = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: index.url(options),
    method: 'get',
})

index.definition = {
    methods: ["get","head"],
    url: '/settings/workspace/signatures',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\App\WorkspaceSignatureController::index
* @see app/Http/Controllers/App/WorkspaceSignatureController.php:23
* @route '/settings/workspace/signatures'
*/
index.url = (options?: RouteQueryOptions) => {
    return index.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\WorkspaceSignatureController::index
* @see app/Http/Controllers/App/WorkspaceSignatureController.php:23
* @route '/settings/workspace/signatures'
*/
index.get = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: index.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\WorkspaceSignatureController::index
* @see app/Http/Controllers/App/WorkspaceSignatureController.php:23
* @route '/settings/workspace/signatures'
*/
index.head = (options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: index.url(options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\App\WorkspaceSignatureController::index
* @see app/Http/Controllers/App/WorkspaceSignatureController.php:23
* @route '/settings/workspace/signatures'
*/
const indexForm = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: index.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\WorkspaceSignatureController::index
* @see app/Http/Controllers/App/WorkspaceSignatureController.php:23
* @route '/settings/workspace/signatures'
*/
indexForm.get = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: index.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\WorkspaceSignatureController::index
* @see app/Http/Controllers/App/WorkspaceSignatureController.php:23
* @route '/settings/workspace/signatures'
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
* @see \App\Http\Controllers\App\WorkspaceSignatureController::store
* @see app/Http/Controllers/App/WorkspaceSignatureController.php:42
* @route '/settings/workspace/signatures'
*/
export const store = (options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: store.url(options),
    method: 'post',
})

store.definition = {
    methods: ["post"],
    url: '/settings/workspace/signatures',
} satisfies RouteDefinition<["post"]>

/**
* @see \App\Http\Controllers\App\WorkspaceSignatureController::store
* @see app/Http/Controllers/App/WorkspaceSignatureController.php:42
* @route '/settings/workspace/signatures'
*/
store.url = (options?: RouteQueryOptions) => {
    return store.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\WorkspaceSignatureController::store
* @see app/Http/Controllers/App/WorkspaceSignatureController.php:42
* @route '/settings/workspace/signatures'
*/
store.post = (options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: store.url(options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\WorkspaceSignatureController::store
* @see app/Http/Controllers/App/WorkspaceSignatureController.php:42
* @route '/settings/workspace/signatures'
*/
const storeForm = (options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: store.url(options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\WorkspaceSignatureController::store
* @see app/Http/Controllers/App/WorkspaceSignatureController.php:42
* @route '/settings/workspace/signatures'
*/
storeForm.post = (options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: store.url(options),
    method: 'post',
})

store.form = storeForm

/**
* @see \App\Http\Controllers\App\WorkspaceSignatureController::update
* @see app/Http/Controllers/App/WorkspaceSignatureController.php:57
* @route '/settings/workspace/signatures/{signature}'
*/
export const update = (args: { signature: string | number | { id: string | number } } | [signature: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'put'> => ({
    url: update.url(args, options),
    method: 'put',
})

update.definition = {
    methods: ["put"],
    url: '/settings/workspace/signatures/{signature}',
} satisfies RouteDefinition<["put"]>

/**
* @see \App\Http\Controllers\App\WorkspaceSignatureController::update
* @see app/Http/Controllers/App/WorkspaceSignatureController.php:57
* @route '/settings/workspace/signatures/{signature}'
*/
update.url = (args: { signature: string | number | { id: string | number } } | [signature: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions) => {
    if (typeof args === 'string' || typeof args === 'number') {
        args = { signature: args }
    }

    if (typeof args === 'object' && !Array.isArray(args) && 'id' in args) {
        args = { signature: args.id }
    }

    if (Array.isArray(args)) {
        args = {
            signature: args[0],
        }
    }

    args = applyUrlDefaults(args)

    const parsedArgs = {
        signature: typeof args.signature === 'object'
        ? args.signature.id
        : args.signature,
    }

    return update.definition.url
            .replace('{signature}', parsedArgs.signature.toString())
            .replace(/\/+$/, '') + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\WorkspaceSignatureController::update
* @see app/Http/Controllers/App/WorkspaceSignatureController.php:57
* @route '/settings/workspace/signatures/{signature}'
*/
update.put = (args: { signature: string | number | { id: string | number } } | [signature: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'put'> => ({
    url: update.url(args, options),
    method: 'put',
})

/**
* @see \App\Http\Controllers\App\WorkspaceSignatureController::update
* @see app/Http/Controllers/App/WorkspaceSignatureController.php:57
* @route '/settings/workspace/signatures/{signature}'
*/
const updateForm = (args: { signature: string | number | { id: string | number } } | [signature: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: update.url(args, {
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'PUT',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\WorkspaceSignatureController::update
* @see app/Http/Controllers/App/WorkspaceSignatureController.php:57
* @route '/settings/workspace/signatures/{signature}'
*/
updateForm.put = (args: { signature: string | number | { id: string | number } } | [signature: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: update.url(args, {
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'PUT',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'post',
})

update.form = updateForm

/**
* @see \App\Http\Controllers\App\WorkspaceSignatureController::destroy
* @see app/Http/Controllers/App/WorkspaceSignatureController.php:76
* @route '/settings/workspace/signatures/{signature}'
*/
export const destroy = (args: { signature: string | number | { id: string | number } } | [signature: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'delete'> => ({
    url: destroy.url(args, options),
    method: 'delete',
})

destroy.definition = {
    methods: ["delete"],
    url: '/settings/workspace/signatures/{signature}',
} satisfies RouteDefinition<["delete"]>

/**
* @see \App\Http\Controllers\App\WorkspaceSignatureController::destroy
* @see app/Http/Controllers/App/WorkspaceSignatureController.php:76
* @route '/settings/workspace/signatures/{signature}'
*/
destroy.url = (args: { signature: string | number | { id: string | number } } | [signature: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions) => {
    if (typeof args === 'string' || typeof args === 'number') {
        args = { signature: args }
    }

    if (typeof args === 'object' && !Array.isArray(args) && 'id' in args) {
        args = { signature: args.id }
    }

    if (Array.isArray(args)) {
        args = {
            signature: args[0],
        }
    }

    args = applyUrlDefaults(args)

    const parsedArgs = {
        signature: typeof args.signature === 'object'
        ? args.signature.id
        : args.signature,
    }

    return destroy.definition.url
            .replace('{signature}', parsedArgs.signature.toString())
            .replace(/\/+$/, '') + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\WorkspaceSignatureController::destroy
* @see app/Http/Controllers/App/WorkspaceSignatureController.php:76
* @route '/settings/workspace/signatures/{signature}'
*/
destroy.delete = (args: { signature: string | number | { id: string | number } } | [signature: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'delete'> => ({
    url: destroy.url(args, options),
    method: 'delete',
})

/**
* @see \App\Http\Controllers\App\WorkspaceSignatureController::destroy
* @see app/Http/Controllers/App/WorkspaceSignatureController.php:76
* @route '/settings/workspace/signatures/{signature}'
*/
const destroyForm = (args: { signature: string | number | { id: string | number } } | [signature: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: destroy.url(args, {
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'DELETE',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\WorkspaceSignatureController::destroy
* @see app/Http/Controllers/App/WorkspaceSignatureController.php:76
* @route '/settings/workspace/signatures/{signature}'
*/
destroyForm.delete = (args: { signature: string | number | { id: string | number } } | [signature: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: destroy.url(args, {
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'DELETE',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'post',
})

destroy.form = destroyForm

const signatures = {
    index: Object.assign(index, index),
    store: Object.assign(store, store),
    update: Object.assign(update, update),
    destroy: Object.assign(destroy, destroy),
}

export default signatures
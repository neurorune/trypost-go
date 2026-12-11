import { queryParams, type RouteQueryOptions, type RouteDefinition, type RouteFormDefinition, applyUrlDefaults } from './../../../wayfinder'
/**
* @see \App\Http\Controllers\Api\IdeaStageController::index
* @see app/Http/Controllers/Api/IdeaStageController.php:24
* @route '/api/idea-stages'
*/
export const index = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: index.url(options),
    method: 'get',
})

index.definition = {
    methods: ["get","head"],
    url: '/api/idea-stages',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\Api\IdeaStageController::index
* @see app/Http/Controllers/Api/IdeaStageController.php:24
* @route '/api/idea-stages'
*/
index.url = (options?: RouteQueryOptions) => {
    return index.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\Api\IdeaStageController::index
* @see app/Http/Controllers/Api/IdeaStageController.php:24
* @route '/api/idea-stages'
*/
index.get = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: index.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Api\IdeaStageController::index
* @see app/Http/Controllers/Api/IdeaStageController.php:24
* @route '/api/idea-stages'
*/
index.head = (options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: index.url(options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\Api\IdeaStageController::index
* @see app/Http/Controllers/Api/IdeaStageController.php:24
* @route '/api/idea-stages'
*/
const indexForm = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: index.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Api\IdeaStageController::index
* @see app/Http/Controllers/Api/IdeaStageController.php:24
* @route '/api/idea-stages'
*/
indexForm.get = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: index.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Api\IdeaStageController::index
* @see app/Http/Controllers/Api/IdeaStageController.php:24
* @route '/api/idea-stages'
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
* @see \App\Http\Controllers\Api\IdeaStageController::store
* @see app/Http/Controllers/Api/IdeaStageController.php:33
* @route '/api/idea-stages'
*/
export const store = (options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: store.url(options),
    method: 'post',
})

store.definition = {
    methods: ["post"],
    url: '/api/idea-stages',
} satisfies RouteDefinition<["post"]>

/**
* @see \App\Http\Controllers\Api\IdeaStageController::store
* @see app/Http/Controllers/Api/IdeaStageController.php:33
* @route '/api/idea-stages'
*/
store.url = (options?: RouteQueryOptions) => {
    return store.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\Api\IdeaStageController::store
* @see app/Http/Controllers/Api/IdeaStageController.php:33
* @route '/api/idea-stages'
*/
store.post = (options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: store.url(options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\Api\IdeaStageController::store
* @see app/Http/Controllers/Api/IdeaStageController.php:33
* @route '/api/idea-stages'
*/
const storeForm = (options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: store.url(options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\Api\IdeaStageController::store
* @see app/Http/Controllers/Api/IdeaStageController.php:33
* @route '/api/idea-stages'
*/
storeForm.post = (options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: store.url(options),
    method: 'post',
})

store.form = storeForm

/**
* @see \App\Http\Controllers\Api\IdeaStageController::reorder
* @see app/Http/Controllers/Api/IdeaStageController.php:42
* @route '/api/idea-stages/order'
*/
export const reorder = (options?: RouteQueryOptions): RouteDefinition<'put'> => ({
    url: reorder.url(options),
    method: 'put',
})

reorder.definition = {
    methods: ["put"],
    url: '/api/idea-stages/order',
} satisfies RouteDefinition<["put"]>

/**
* @see \App\Http\Controllers\Api\IdeaStageController::reorder
* @see app/Http/Controllers/Api/IdeaStageController.php:42
* @route '/api/idea-stages/order'
*/
reorder.url = (options?: RouteQueryOptions) => {
    return reorder.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\Api\IdeaStageController::reorder
* @see app/Http/Controllers/Api/IdeaStageController.php:42
* @route '/api/idea-stages/order'
*/
reorder.put = (options?: RouteQueryOptions): RouteDefinition<'put'> => ({
    url: reorder.url(options),
    method: 'put',
})

/**
* @see \App\Http\Controllers\Api\IdeaStageController::reorder
* @see app/Http/Controllers/Api/IdeaStageController.php:42
* @route '/api/idea-stages/order'
*/
const reorderForm = (options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: reorder.url({
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'PUT',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'post',
})

/**
* @see \App\Http\Controllers\Api\IdeaStageController::reorder
* @see app/Http/Controllers/Api/IdeaStageController.php:42
* @route '/api/idea-stages/order'
*/
reorderForm.put = (options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: reorder.url({
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'PUT',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'post',
})

reorder.form = reorderForm

/**
* @see \App\Http\Controllers\Api\IdeaStageController::update
* @see app/Http/Controllers/Api/IdeaStageController.php:51
* @route '/api/idea-stages/{ideaStage}'
*/
export const update = (args: { ideaStage: string | number | { id: string | number } } | [ideaStage: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'put'> => ({
    url: update.url(args, options),
    method: 'put',
})

update.definition = {
    methods: ["put"],
    url: '/api/idea-stages/{ideaStage}',
} satisfies RouteDefinition<["put"]>

/**
* @see \App\Http\Controllers\Api\IdeaStageController::update
* @see app/Http/Controllers/Api/IdeaStageController.php:51
* @route '/api/idea-stages/{ideaStage}'
*/
update.url = (args: { ideaStage: string | number | { id: string | number } } | [ideaStage: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions) => {
    if (typeof args === 'string' || typeof args === 'number') {
        args = { ideaStage: args }
    }

    if (typeof args === 'object' && !Array.isArray(args) && 'id' in args) {
        args = { ideaStage: args.id }
    }

    if (Array.isArray(args)) {
        args = {
            ideaStage: args[0],
        }
    }

    args = applyUrlDefaults(args)

    const parsedArgs = {
        ideaStage: typeof args.ideaStage === 'object'
        ? args.ideaStage.id
        : args.ideaStage,
    }

    return update.definition.url
            .replace('{ideaStage}', parsedArgs.ideaStage.toString())
            .replace(/\/+$/, '') + queryParams(options)
}

/**
* @see \App\Http\Controllers\Api\IdeaStageController::update
* @see app/Http/Controllers/Api/IdeaStageController.php:51
* @route '/api/idea-stages/{ideaStage}'
*/
update.put = (args: { ideaStage: string | number | { id: string | number } } | [ideaStage: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'put'> => ({
    url: update.url(args, options),
    method: 'put',
})

/**
* @see \App\Http\Controllers\Api\IdeaStageController::update
* @see app/Http/Controllers/Api/IdeaStageController.php:51
* @route '/api/idea-stages/{ideaStage}'
*/
const updateForm = (args: { ideaStage: string | number | { id: string | number } } | [ideaStage: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: update.url(args, {
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'PUT',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'post',
})

/**
* @see \App\Http\Controllers\Api\IdeaStageController::update
* @see app/Http/Controllers/Api/IdeaStageController.php:51
* @route '/api/idea-stages/{ideaStage}'
*/
updateForm.put = (args: { ideaStage: string | number | { id: string | number } } | [ideaStage: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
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
* @see \App\Http\Controllers\Api\IdeaStageController::destroy
* @see app/Http/Controllers/Api/IdeaStageController.php:56
* @route '/api/idea-stages/{ideaStage}'
*/
export const destroy = (args: { ideaStage: string | number | { id: string | number } } | [ideaStage: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'delete'> => ({
    url: destroy.url(args, options),
    method: 'delete',
})

destroy.definition = {
    methods: ["delete"],
    url: '/api/idea-stages/{ideaStage}',
} satisfies RouteDefinition<["delete"]>

/**
* @see \App\Http\Controllers\Api\IdeaStageController::destroy
* @see app/Http/Controllers/Api/IdeaStageController.php:56
* @route '/api/idea-stages/{ideaStage}'
*/
destroy.url = (args: { ideaStage: string | number | { id: string | number } } | [ideaStage: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions) => {
    if (typeof args === 'string' || typeof args === 'number') {
        args = { ideaStage: args }
    }

    if (typeof args === 'object' && !Array.isArray(args) && 'id' in args) {
        args = { ideaStage: args.id }
    }

    if (Array.isArray(args)) {
        args = {
            ideaStage: args[0],
        }
    }

    args = applyUrlDefaults(args)

    const parsedArgs = {
        ideaStage: typeof args.ideaStage === 'object'
        ? args.ideaStage.id
        : args.ideaStage,
    }

    return destroy.definition.url
            .replace('{ideaStage}', parsedArgs.ideaStage.toString())
            .replace(/\/+$/, '') + queryParams(options)
}

/**
* @see \App\Http\Controllers\Api\IdeaStageController::destroy
* @see app/Http/Controllers/Api/IdeaStageController.php:56
* @route '/api/idea-stages/{ideaStage}'
*/
destroy.delete = (args: { ideaStage: string | number | { id: string | number } } | [ideaStage: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'delete'> => ({
    url: destroy.url(args, options),
    method: 'delete',
})

/**
* @see \App\Http\Controllers\Api\IdeaStageController::destroy
* @see app/Http/Controllers/Api/IdeaStageController.php:56
* @route '/api/idea-stages/{ideaStage}'
*/
const destroyForm = (args: { ideaStage: string | number | { id: string | number } } | [ideaStage: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: destroy.url(args, {
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'DELETE',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'post',
})

/**
* @see \App\Http\Controllers\Api\IdeaStageController::destroy
* @see app/Http/Controllers/Api/IdeaStageController.php:56
* @route '/api/idea-stages/{ideaStage}'
*/
destroyForm.delete = (args: { ideaStage: string | number | { id: string | number } } | [ideaStage: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: destroy.url(args, {
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'DELETE',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'post',
})

destroy.form = destroyForm

const ideaStages = {
    index: Object.assign(index, index),
    store: Object.assign(store, store),
    reorder: Object.assign(reorder, reorder),
    update: Object.assign(update, update),
    destroy: Object.assign(destroy, destroy),
}

export default ideaStages
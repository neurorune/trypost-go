import { queryParams, type RouteQueryOptions, type RouteDefinition, type RouteFormDefinition, applyUrlDefaults } from './../../../wayfinder'
/**
* @see \App\Http\Controllers\Api\IdeaController::index
* @see app/Http/Controllers/Api/IdeaController.php:27
* @route '/api/ideas'
*/
export const index = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: index.url(options),
    method: 'get',
})

index.definition = {
    methods: ["get","head"],
    url: '/api/ideas',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\Api\IdeaController::index
* @see app/Http/Controllers/Api/IdeaController.php:27
* @route '/api/ideas'
*/
index.url = (options?: RouteQueryOptions) => {
    return index.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\Api\IdeaController::index
* @see app/Http/Controllers/Api/IdeaController.php:27
* @route '/api/ideas'
*/
index.get = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: index.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Api\IdeaController::index
* @see app/Http/Controllers/Api/IdeaController.php:27
* @route '/api/ideas'
*/
index.head = (options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: index.url(options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\Api\IdeaController::index
* @see app/Http/Controllers/Api/IdeaController.php:27
* @route '/api/ideas'
*/
const indexForm = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: index.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Api\IdeaController::index
* @see app/Http/Controllers/Api/IdeaController.php:27
* @route '/api/ideas'
*/
indexForm.get = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: index.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Api\IdeaController::index
* @see app/Http/Controllers/Api/IdeaController.php:27
* @route '/api/ideas'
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
* @see \App\Http\Controllers\Api\IdeaController::store
* @see app/Http/Controllers/Api/IdeaController.php:43
* @route '/api/ideas'
*/
export const store = (options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: store.url(options),
    method: 'post',
})

store.definition = {
    methods: ["post"],
    url: '/api/ideas',
} satisfies RouteDefinition<["post"]>

/**
* @see \App\Http\Controllers\Api\IdeaController::store
* @see app/Http/Controllers/Api/IdeaController.php:43
* @route '/api/ideas'
*/
store.url = (options?: RouteQueryOptions) => {
    return store.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\Api\IdeaController::store
* @see app/Http/Controllers/Api/IdeaController.php:43
* @route '/api/ideas'
*/
store.post = (options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: store.url(options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\Api\IdeaController::store
* @see app/Http/Controllers/Api/IdeaController.php:43
* @route '/api/ideas'
*/
const storeForm = (options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: store.url(options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\Api\IdeaController::store
* @see app/Http/Controllers/Api/IdeaController.php:43
* @route '/api/ideas'
*/
storeForm.post = (options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: store.url(options),
    method: 'post',
})

store.form = storeForm

/**
* @see \App\Http\Controllers\Api\IdeaController::bulkDestroy
* @see app/Http/Controllers/Api/IdeaController.php:66
* @route '/api/ideas'
*/
export const bulkDestroy = (options?: RouteQueryOptions): RouteDefinition<'delete'> => ({
    url: bulkDestroy.url(options),
    method: 'delete',
})

bulkDestroy.definition = {
    methods: ["delete"],
    url: '/api/ideas',
} satisfies RouteDefinition<["delete"]>

/**
* @see \App\Http\Controllers\Api\IdeaController::bulkDestroy
* @see app/Http/Controllers/Api/IdeaController.php:66
* @route '/api/ideas'
*/
bulkDestroy.url = (options?: RouteQueryOptions) => {
    return bulkDestroy.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\Api\IdeaController::bulkDestroy
* @see app/Http/Controllers/Api/IdeaController.php:66
* @route '/api/ideas'
*/
bulkDestroy.delete = (options?: RouteQueryOptions): RouteDefinition<'delete'> => ({
    url: bulkDestroy.url(options),
    method: 'delete',
})

/**
* @see \App\Http\Controllers\Api\IdeaController::bulkDestroy
* @see app/Http/Controllers/Api/IdeaController.php:66
* @route '/api/ideas'
*/
const bulkDestroyForm = (options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: bulkDestroy.url({
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'DELETE',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'post',
})

/**
* @see \App\Http\Controllers\Api\IdeaController::bulkDestroy
* @see app/Http/Controllers/Api/IdeaController.php:66
* @route '/api/ideas'
*/
bulkDestroyForm.delete = (options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: bulkDestroy.url({
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'DELETE',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'post',
})

bulkDestroy.form = bulkDestroyForm

/**
* @see \App\Http\Controllers\Api\IdeaController::show
* @see app/Http/Controllers/Api/IdeaController.php:36
* @route '/api/ideas/{idea}'
*/
export const show = (args: { idea: string | number | { id: string | number } } | [idea: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: show.url(args, options),
    method: 'get',
})

show.definition = {
    methods: ["get","head"],
    url: '/api/ideas/{idea}',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\Api\IdeaController::show
* @see app/Http/Controllers/Api/IdeaController.php:36
* @route '/api/ideas/{idea}'
*/
show.url = (args: { idea: string | number | { id: string | number } } | [idea: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions) => {
    if (typeof args === 'string' || typeof args === 'number') {
        args = { idea: args }
    }

    if (typeof args === 'object' && !Array.isArray(args) && 'id' in args) {
        args = { idea: args.id }
    }

    if (Array.isArray(args)) {
        args = {
            idea: args[0],
        }
    }

    args = applyUrlDefaults(args)

    const parsedArgs = {
        idea: typeof args.idea === 'object'
        ? args.idea.id
        : args.idea,
    }

    return show.definition.url
            .replace('{idea}', parsedArgs.idea.toString())
            .replace(/\/+$/, '') + queryParams(options)
}

/**
* @see \App\Http\Controllers\Api\IdeaController::show
* @see app/Http/Controllers/Api/IdeaController.php:36
* @route '/api/ideas/{idea}'
*/
show.get = (args: { idea: string | number | { id: string | number } } | [idea: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: show.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Api\IdeaController::show
* @see app/Http/Controllers/Api/IdeaController.php:36
* @route '/api/ideas/{idea}'
*/
show.head = (args: { idea: string | number | { id: string | number } } | [idea: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: show.url(args, options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\Api\IdeaController::show
* @see app/Http/Controllers/Api/IdeaController.php:36
* @route '/api/ideas/{idea}'
*/
const showForm = (args: { idea: string | number | { id: string | number } } | [idea: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: show.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Api\IdeaController::show
* @see app/Http/Controllers/Api/IdeaController.php:36
* @route '/api/ideas/{idea}'
*/
showForm.get = (args: { idea: string | number | { id: string | number } } | [idea: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: show.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Api\IdeaController::show
* @see app/Http/Controllers/Api/IdeaController.php:36
* @route '/api/ideas/{idea}'
*/
showForm.head = (args: { idea: string | number | { id: string | number } } | [idea: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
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
* @see \App\Http\Controllers\Api\IdeaController::update
* @see app/Http/Controllers/Api/IdeaController.php:52
* @route '/api/ideas/{idea}'
*/
export const update = (args: { idea: string | number | { id: string | number } } | [idea: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'put'> => ({
    url: update.url(args, options),
    method: 'put',
})

update.definition = {
    methods: ["put"],
    url: '/api/ideas/{idea}',
} satisfies RouteDefinition<["put"]>

/**
* @see \App\Http\Controllers\Api\IdeaController::update
* @see app/Http/Controllers/Api/IdeaController.php:52
* @route '/api/ideas/{idea}'
*/
update.url = (args: { idea: string | number | { id: string | number } } | [idea: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions) => {
    if (typeof args === 'string' || typeof args === 'number') {
        args = { idea: args }
    }

    if (typeof args === 'object' && !Array.isArray(args) && 'id' in args) {
        args = { idea: args.id }
    }

    if (Array.isArray(args)) {
        args = {
            idea: args[0],
        }
    }

    args = applyUrlDefaults(args)

    const parsedArgs = {
        idea: typeof args.idea === 'object'
        ? args.idea.id
        : args.idea,
    }

    return update.definition.url
            .replace('{idea}', parsedArgs.idea.toString())
            .replace(/\/+$/, '') + queryParams(options)
}

/**
* @see \App\Http\Controllers\Api\IdeaController::update
* @see app/Http/Controllers/Api/IdeaController.php:52
* @route '/api/ideas/{idea}'
*/
update.put = (args: { idea: string | number | { id: string | number } } | [idea: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'put'> => ({
    url: update.url(args, options),
    method: 'put',
})

/**
* @see \App\Http\Controllers\Api\IdeaController::update
* @see app/Http/Controllers/Api/IdeaController.php:52
* @route '/api/ideas/{idea}'
*/
const updateForm = (args: { idea: string | number | { id: string | number } } | [idea: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: update.url(args, {
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'PUT',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'post',
})

/**
* @see \App\Http\Controllers\Api\IdeaController::update
* @see app/Http/Controllers/Api/IdeaController.php:52
* @route '/api/ideas/{idea}'
*/
updateForm.put = (args: { idea: string | number | { id: string | number } } | [idea: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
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
* @see \App\Http\Controllers\Api\IdeaController::destroy
* @see app/Http/Controllers/Api/IdeaController.php:57
* @route '/api/ideas/{idea}'
*/
export const destroy = (args: { idea: string | number | { id: string | number } } | [idea: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'delete'> => ({
    url: destroy.url(args, options),
    method: 'delete',
})

destroy.definition = {
    methods: ["delete"],
    url: '/api/ideas/{idea}',
} satisfies RouteDefinition<["delete"]>

/**
* @see \App\Http\Controllers\Api\IdeaController::destroy
* @see app/Http/Controllers/Api/IdeaController.php:57
* @route '/api/ideas/{idea}'
*/
destroy.url = (args: { idea: string | number | { id: string | number } } | [idea: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions) => {
    if (typeof args === 'string' || typeof args === 'number') {
        args = { idea: args }
    }

    if (typeof args === 'object' && !Array.isArray(args) && 'id' in args) {
        args = { idea: args.id }
    }

    if (Array.isArray(args)) {
        args = {
            idea: args[0],
        }
    }

    args = applyUrlDefaults(args)

    const parsedArgs = {
        idea: typeof args.idea === 'object'
        ? args.idea.id
        : args.idea,
    }

    return destroy.definition.url
            .replace('{idea}', parsedArgs.idea.toString())
            .replace(/\/+$/, '') + queryParams(options)
}

/**
* @see \App\Http\Controllers\Api\IdeaController::destroy
* @see app/Http/Controllers/Api/IdeaController.php:57
* @route '/api/ideas/{idea}'
*/
destroy.delete = (args: { idea: string | number | { id: string | number } } | [idea: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'delete'> => ({
    url: destroy.url(args, options),
    method: 'delete',
})

/**
* @see \App\Http\Controllers\Api\IdeaController::destroy
* @see app/Http/Controllers/Api/IdeaController.php:57
* @route '/api/ideas/{idea}'
*/
const destroyForm = (args: { idea: string | number | { id: string | number } } | [idea: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: destroy.url(args, {
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'DELETE',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'post',
})

/**
* @see \App\Http\Controllers\Api\IdeaController::destroy
* @see app/Http/Controllers/Api/IdeaController.php:57
* @route '/api/ideas/{idea}'
*/
destroyForm.delete = (args: { idea: string | number | { id: string | number } } | [idea: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: destroy.url(args, {
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'DELETE',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'post',
})

destroy.form = destroyForm

/**
* @see \App\Http\Controllers\Api\IdeaController::duplicate
* @see app/Http/Controllers/Api/IdeaController.php:73
* @route '/api/ideas/{idea}/duplicate'
*/
export const duplicate = (args: { idea: string | number | { id: string | number } } | [idea: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: duplicate.url(args, options),
    method: 'post',
})

duplicate.definition = {
    methods: ["post"],
    url: '/api/ideas/{idea}/duplicate',
} satisfies RouteDefinition<["post"]>

/**
* @see \App\Http\Controllers\Api\IdeaController::duplicate
* @see app/Http/Controllers/Api/IdeaController.php:73
* @route '/api/ideas/{idea}/duplicate'
*/
duplicate.url = (args: { idea: string | number | { id: string | number } } | [idea: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions) => {
    if (typeof args === 'string' || typeof args === 'number') {
        args = { idea: args }
    }

    if (typeof args === 'object' && !Array.isArray(args) && 'id' in args) {
        args = { idea: args.id }
    }

    if (Array.isArray(args)) {
        args = {
            idea: args[0],
        }
    }

    args = applyUrlDefaults(args)

    const parsedArgs = {
        idea: typeof args.idea === 'object'
        ? args.idea.id
        : args.idea,
    }

    return duplicate.definition.url
            .replace('{idea}', parsedArgs.idea.toString())
            .replace(/\/+$/, '') + queryParams(options)
}

/**
* @see \App\Http\Controllers\Api\IdeaController::duplicate
* @see app/Http/Controllers/Api/IdeaController.php:73
* @route '/api/ideas/{idea}/duplicate'
*/
duplicate.post = (args: { idea: string | number | { id: string | number } } | [idea: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: duplicate.url(args, options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\Api\IdeaController::duplicate
* @see app/Http/Controllers/Api/IdeaController.php:73
* @route '/api/ideas/{idea}/duplicate'
*/
const duplicateForm = (args: { idea: string | number | { id: string | number } } | [idea: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: duplicate.url(args, options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\Api\IdeaController::duplicate
* @see app/Http/Controllers/Api/IdeaController.php:73
* @route '/api/ideas/{idea}/duplicate'
*/
duplicateForm.post = (args: { idea: string | number | { id: string | number } } | [idea: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: duplicate.url(args, options),
    method: 'post',
})

duplicate.form = duplicateForm

/**
* @see \App\Http\Controllers\Api\IdeaController::move
* @see app/Http/Controllers/Api/IdeaController.php:84
* @route '/api/ideas/{idea}/move'
*/
export const move = (args: { idea: string | number | { id: string | number } } | [idea: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'put'> => ({
    url: move.url(args, options),
    method: 'put',
})

move.definition = {
    methods: ["put"],
    url: '/api/ideas/{idea}/move',
} satisfies RouteDefinition<["put"]>

/**
* @see \App\Http\Controllers\Api\IdeaController::move
* @see app/Http/Controllers/Api/IdeaController.php:84
* @route '/api/ideas/{idea}/move'
*/
move.url = (args: { idea: string | number | { id: string | number } } | [idea: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions) => {
    if (typeof args === 'string' || typeof args === 'number') {
        args = { idea: args }
    }

    if (typeof args === 'object' && !Array.isArray(args) && 'id' in args) {
        args = { idea: args.id }
    }

    if (Array.isArray(args)) {
        args = {
            idea: args[0],
        }
    }

    args = applyUrlDefaults(args)

    const parsedArgs = {
        idea: typeof args.idea === 'object'
        ? args.idea.id
        : args.idea,
    }

    return move.definition.url
            .replace('{idea}', parsedArgs.idea.toString())
            .replace(/\/+$/, '') + queryParams(options)
}

/**
* @see \App\Http\Controllers\Api\IdeaController::move
* @see app/Http/Controllers/Api/IdeaController.php:84
* @route '/api/ideas/{idea}/move'
*/
move.put = (args: { idea: string | number | { id: string | number } } | [idea: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'put'> => ({
    url: move.url(args, options),
    method: 'put',
})

/**
* @see \App\Http\Controllers\Api\IdeaController::move
* @see app/Http/Controllers/Api/IdeaController.php:84
* @route '/api/ideas/{idea}/move'
*/
const moveForm = (args: { idea: string | number | { id: string | number } } | [idea: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: move.url(args, {
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'PUT',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'post',
})

/**
* @see \App\Http\Controllers\Api\IdeaController::move
* @see app/Http/Controllers/Api/IdeaController.php:84
* @route '/api/ideas/{idea}/move'
*/
moveForm.put = (args: { idea: string | number | { id: string | number } } | [idea: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: move.url(args, {
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'PUT',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'post',
})

move.form = moveForm

const ideas = {
    index: Object.assign(index, index),
    store: Object.assign(store, store),
    bulkDestroy: Object.assign(bulkDestroy, bulkDestroy),
    show: Object.assign(show, show),
    update: Object.assign(update, update),
    destroy: Object.assign(destroy, destroy),
    duplicate: Object.assign(duplicate, duplicate),
    move: Object.assign(move, move),
}

export default ideas
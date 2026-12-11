import { queryParams, type RouteQueryOptions, type RouteDefinition, type RouteFormDefinition, applyUrlDefaults } from './../../../../wayfinder'
/**
* @see \App\Http\Controllers\App\IdeaController::index
* @see app/Http/Controllers/App/IdeaController.php:27
* @route '/create/ideas'
*/
export const index = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: index.url(options),
    method: 'get',
})

index.definition = {
    methods: ["get","head"],
    url: '/create/ideas',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\App\IdeaController::index
* @see app/Http/Controllers/App/IdeaController.php:27
* @route '/create/ideas'
*/
index.url = (options?: RouteQueryOptions) => {
    return index.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\IdeaController::index
* @see app/Http/Controllers/App/IdeaController.php:27
* @route '/create/ideas'
*/
index.get = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: index.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\IdeaController::index
* @see app/Http/Controllers/App/IdeaController.php:27
* @route '/create/ideas'
*/
index.head = (options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: index.url(options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\App\IdeaController::index
* @see app/Http/Controllers/App/IdeaController.php:27
* @route '/create/ideas'
*/
const indexForm = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: index.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\IdeaController::index
* @see app/Http/Controllers/App/IdeaController.php:27
* @route '/create/ideas'
*/
indexForm.get = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: index.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\IdeaController::index
* @see app/Http/Controllers/App/IdeaController.php:27
* @route '/create/ideas'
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
* @see \App\Http\Controllers\App\IdeaController::create
* @see app/Http/Controllers/App/IdeaController.php:32
* @route '/create/ideas/new'
*/
export const create = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: create.url(options),
    method: 'get',
})

create.definition = {
    methods: ["get","head"],
    url: '/create/ideas/new',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\App\IdeaController::create
* @see app/Http/Controllers/App/IdeaController.php:32
* @route '/create/ideas/new'
*/
create.url = (options?: RouteQueryOptions) => {
    return create.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\IdeaController::create
* @see app/Http/Controllers/App/IdeaController.php:32
* @route '/create/ideas/new'
*/
create.get = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: create.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\IdeaController::create
* @see app/Http/Controllers/App/IdeaController.php:32
* @route '/create/ideas/new'
*/
create.head = (options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: create.url(options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\App\IdeaController::create
* @see app/Http/Controllers/App/IdeaController.php:32
* @route '/create/ideas/new'
*/
const createForm = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: create.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\IdeaController::create
* @see app/Http/Controllers/App/IdeaController.php:32
* @route '/create/ideas/new'
*/
createForm.get = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: create.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\IdeaController::create
* @see app/Http/Controllers/App/IdeaController.php:32
* @route '/create/ideas/new'
*/
createForm.head = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: create.url({
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'HEAD',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'get',
})

create.form = createForm

/**
* @see \App\Http\Controllers\App\IdeaGenerateController::__invoke
* @see app/Http/Controllers/App/IdeaGenerateController.php:19
* @route '/create/ideas/generate'
*/
export const generate = (options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: generate.url(options),
    method: 'post',
})

generate.definition = {
    methods: ["post"],
    url: '/create/ideas/generate',
} satisfies RouteDefinition<["post"]>

/**
* @see \App\Http\Controllers\App\IdeaGenerateController::__invoke
* @see app/Http/Controllers/App/IdeaGenerateController.php:19
* @route '/create/ideas/generate'
*/
generate.url = (options?: RouteQueryOptions) => {
    return generate.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\IdeaGenerateController::__invoke
* @see app/Http/Controllers/App/IdeaGenerateController.php:19
* @route '/create/ideas/generate'
*/
generate.post = (options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: generate.url(options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\IdeaGenerateController::__invoke
* @see app/Http/Controllers/App/IdeaGenerateController.php:19
* @route '/create/ideas/generate'
*/
const generateForm = (options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: generate.url(options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\IdeaGenerateController::__invoke
* @see app/Http/Controllers/App/IdeaGenerateController.php:19
* @route '/create/ideas/generate'
*/
generateForm.post = (options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: generate.url(options),
    method: 'post',
})

generate.form = generateForm

/**
* @see \App\Http\Controllers\App\IdeaController::show
* @see app/Http/Controllers/App/IdeaController.php:43
* @route '/create/ideas/{idea}'
*/
export const show = (args: { idea: string | number | { id: string | number } } | [idea: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: show.url(args, options),
    method: 'get',
})

show.definition = {
    methods: ["get","head"],
    url: '/create/ideas/{idea}',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\App\IdeaController::show
* @see app/Http/Controllers/App/IdeaController.php:43
* @route '/create/ideas/{idea}'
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
* @see \App\Http\Controllers\App\IdeaController::show
* @see app/Http/Controllers/App/IdeaController.php:43
* @route '/create/ideas/{idea}'
*/
show.get = (args: { idea: string | number | { id: string | number } } | [idea: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: show.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\IdeaController::show
* @see app/Http/Controllers/App/IdeaController.php:43
* @route '/create/ideas/{idea}'
*/
show.head = (args: { idea: string | number | { id: string | number } } | [idea: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: show.url(args, options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\App\IdeaController::show
* @see app/Http/Controllers/App/IdeaController.php:43
* @route '/create/ideas/{idea}'
*/
const showForm = (args: { idea: string | number | { id: string | number } } | [idea: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: show.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\IdeaController::show
* @see app/Http/Controllers/App/IdeaController.php:43
* @route '/create/ideas/{idea}'
*/
showForm.get = (args: { idea: string | number | { id: string | number } } | [idea: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: show.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\IdeaController::show
* @see app/Http/Controllers/App/IdeaController.php:43
* @route '/create/ideas/{idea}'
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
* @see \App\Http\Controllers\App\IdeaController::store
* @see app/Http/Controllers/App/IdeaController.php:53
* @route '/create/ideas'
*/
export const store = (options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: store.url(options),
    method: 'post',
})

store.definition = {
    methods: ["post"],
    url: '/create/ideas',
} satisfies RouteDefinition<["post"]>

/**
* @see \App\Http\Controllers\App\IdeaController::store
* @see app/Http/Controllers/App/IdeaController.php:53
* @route '/create/ideas'
*/
store.url = (options?: RouteQueryOptions) => {
    return store.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\IdeaController::store
* @see app/Http/Controllers/App/IdeaController.php:53
* @route '/create/ideas'
*/
store.post = (options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: store.url(options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\IdeaController::store
* @see app/Http/Controllers/App/IdeaController.php:53
* @route '/create/ideas'
*/
const storeForm = (options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: store.url(options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\IdeaController::store
* @see app/Http/Controllers/App/IdeaController.php:53
* @route '/create/ideas'
*/
storeForm.post = (options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: store.url(options),
    method: 'post',
})

store.form = storeForm

/**
* @see \App\Http\Controllers\App\IdeaController::bulkDestroy
* @see app/Http/Controllers/App/IdeaController.php:76
* @route '/create/ideas'
*/
export const bulkDestroy = (options?: RouteQueryOptions): RouteDefinition<'delete'> => ({
    url: bulkDestroy.url(options),
    method: 'delete',
})

bulkDestroy.definition = {
    methods: ["delete"],
    url: '/create/ideas',
} satisfies RouteDefinition<["delete"]>

/**
* @see \App\Http\Controllers\App\IdeaController::bulkDestroy
* @see app/Http/Controllers/App/IdeaController.php:76
* @route '/create/ideas'
*/
bulkDestroy.url = (options?: RouteQueryOptions) => {
    return bulkDestroy.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\IdeaController::bulkDestroy
* @see app/Http/Controllers/App/IdeaController.php:76
* @route '/create/ideas'
*/
bulkDestroy.delete = (options?: RouteQueryOptions): RouteDefinition<'delete'> => ({
    url: bulkDestroy.url(options),
    method: 'delete',
})

/**
* @see \App\Http\Controllers\App\IdeaController::bulkDestroy
* @see app/Http/Controllers/App/IdeaController.php:76
* @route '/create/ideas'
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
* @see \App\Http\Controllers\App\IdeaController::bulkDestroy
* @see app/Http/Controllers/App/IdeaController.php:76
* @route '/create/ideas'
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
* @see \App\Http\Controllers\App\IdeaController::update
* @see app/Http/Controllers/App/IdeaController.php:60
* @route '/create/ideas/{idea}'
*/
export const update = (args: { idea: string | number | { id: string | number } } | [idea: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'put'> => ({
    url: update.url(args, options),
    method: 'put',
})

update.definition = {
    methods: ["put"],
    url: '/create/ideas/{idea}',
} satisfies RouteDefinition<["put"]>

/**
* @see \App\Http\Controllers\App\IdeaController::update
* @see app/Http/Controllers/App/IdeaController.php:60
* @route '/create/ideas/{idea}'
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
* @see \App\Http\Controllers\App\IdeaController::update
* @see app/Http/Controllers/App/IdeaController.php:60
* @route '/create/ideas/{idea}'
*/
update.put = (args: { idea: string | number | { id: string | number } } | [idea: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'put'> => ({
    url: update.url(args, options),
    method: 'put',
})

/**
* @see \App\Http\Controllers\App\IdeaController::update
* @see app/Http/Controllers/App/IdeaController.php:60
* @route '/create/ideas/{idea}'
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
* @see \App\Http\Controllers\App\IdeaController::update
* @see app/Http/Controllers/App/IdeaController.php:60
* @route '/create/ideas/{idea}'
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
* @see \App\Http\Controllers\App\IdeaController::destroy
* @see app/Http/Controllers/App/IdeaController.php:67
* @route '/create/ideas/{idea}'
*/
export const destroy = (args: { idea: string | number | { id: string | number } } | [idea: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'delete'> => ({
    url: destroy.url(args, options),
    method: 'delete',
})

destroy.definition = {
    methods: ["delete"],
    url: '/create/ideas/{idea}',
} satisfies RouteDefinition<["delete"]>

/**
* @see \App\Http\Controllers\App\IdeaController::destroy
* @see app/Http/Controllers/App/IdeaController.php:67
* @route '/create/ideas/{idea}'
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
* @see \App\Http\Controllers\App\IdeaController::destroy
* @see app/Http/Controllers/App/IdeaController.php:67
* @route '/create/ideas/{idea}'
*/
destroy.delete = (args: { idea: string | number | { id: string | number } } | [idea: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'delete'> => ({
    url: destroy.url(args, options),
    method: 'delete',
})

/**
* @see \App\Http\Controllers\App\IdeaController::destroy
* @see app/Http/Controllers/App/IdeaController.php:67
* @route '/create/ideas/{idea}'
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
* @see \App\Http\Controllers\App\IdeaController::destroy
* @see app/Http/Controllers/App/IdeaController.php:67
* @route '/create/ideas/{idea}'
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
* @see \App\Http\Controllers\App\IdeaController::duplicate
* @see app/Http/Controllers/App/IdeaController.php:83
* @route '/create/ideas/{idea}/duplicate'
*/
export const duplicate = (args: { idea: string | number | { id: string | number } } | [idea: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: duplicate.url(args, options),
    method: 'post',
})

duplicate.definition = {
    methods: ["post"],
    url: '/create/ideas/{idea}/duplicate',
} satisfies RouteDefinition<["post"]>

/**
* @see \App\Http\Controllers\App\IdeaController::duplicate
* @see app/Http/Controllers/App/IdeaController.php:83
* @route '/create/ideas/{idea}/duplicate'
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
* @see \App\Http\Controllers\App\IdeaController::duplicate
* @see app/Http/Controllers/App/IdeaController.php:83
* @route '/create/ideas/{idea}/duplicate'
*/
duplicate.post = (args: { idea: string | number | { id: string | number } } | [idea: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: duplicate.url(args, options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\IdeaController::duplicate
* @see app/Http/Controllers/App/IdeaController.php:83
* @route '/create/ideas/{idea}/duplicate'
*/
const duplicateForm = (args: { idea: string | number | { id: string | number } } | [idea: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: duplicate.url(args, options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\IdeaController::duplicate
* @see app/Http/Controllers/App/IdeaController.php:83
* @route '/create/ideas/{idea}/duplicate'
*/
duplicateForm.post = (args: { idea: string | number | { id: string | number } } | [idea: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: duplicate.url(args, options),
    method: 'post',
})

duplicate.form = duplicateForm

/**
* @see \App\Http\Controllers\App\IdeaController::move
* @see app/Http/Controllers/App/IdeaController.php:92
* @route '/create/ideas/{idea}/move'
*/
export const move = (args: { idea: string | number | { id: string | number } } | [idea: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'put'> => ({
    url: move.url(args, options),
    method: 'put',
})

move.definition = {
    methods: ["put"],
    url: '/create/ideas/{idea}/move',
} satisfies RouteDefinition<["put"]>

/**
* @see \App\Http\Controllers\App\IdeaController::move
* @see app/Http/Controllers/App/IdeaController.php:92
* @route '/create/ideas/{idea}/move'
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
* @see \App\Http\Controllers\App\IdeaController::move
* @see app/Http/Controllers/App/IdeaController.php:92
* @route '/create/ideas/{idea}/move'
*/
move.put = (args: { idea: string | number | { id: string | number } } | [idea: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'put'> => ({
    url: move.url(args, options),
    method: 'put',
})

/**
* @see \App\Http\Controllers\App\IdeaController::move
* @see app/Http/Controllers/App/IdeaController.php:92
* @route '/create/ideas/{idea}/move'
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
* @see \App\Http\Controllers\App\IdeaController::move
* @see app/Http/Controllers/App/IdeaController.php:92
* @route '/create/ideas/{idea}/move'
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
    create: Object.assign(create, create),
    generate: Object.assign(generate, generate),
    show: Object.assign(show, show),
    store: Object.assign(store, store),
    bulkDestroy: Object.assign(bulkDestroy, bulkDestroy),
    update: Object.assign(update, update),
    destroy: Object.assign(destroy, destroy),
    duplicate: Object.assign(duplicate, duplicate),
    move: Object.assign(move, move),
}

export default ideas
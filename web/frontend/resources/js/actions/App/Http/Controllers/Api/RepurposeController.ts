import { queryParams, type RouteQueryOptions, type RouteDefinition, type RouteFormDefinition, applyUrlDefaults } from './../../../../../wayfinder'
/**
* @see \App\Http\Controllers\Api\RepurposeController::sourceFormats
* @see app/Http/Controllers/Api/RepurposeController.php:113
* @route '/api/repurpose-source-formats'
*/
export const sourceFormats = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: sourceFormats.url(options),
    method: 'get',
})

sourceFormats.definition = {
    methods: ["get","head"],
    url: '/api/repurpose-source-formats',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\Api\RepurposeController::sourceFormats
* @see app/Http/Controllers/Api/RepurposeController.php:113
* @route '/api/repurpose-source-formats'
*/
sourceFormats.url = (options?: RouteQueryOptions) => {
    return sourceFormats.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\Api\RepurposeController::sourceFormats
* @see app/Http/Controllers/Api/RepurposeController.php:113
* @route '/api/repurpose-source-formats'
*/
sourceFormats.get = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: sourceFormats.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Api\RepurposeController::sourceFormats
* @see app/Http/Controllers/Api/RepurposeController.php:113
* @route '/api/repurpose-source-formats'
*/
sourceFormats.head = (options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: sourceFormats.url(options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\Api\RepurposeController::sourceFormats
* @see app/Http/Controllers/Api/RepurposeController.php:113
* @route '/api/repurpose-source-formats'
*/
const sourceFormatsForm = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: sourceFormats.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Api\RepurposeController::sourceFormats
* @see app/Http/Controllers/Api/RepurposeController.php:113
* @route '/api/repurpose-source-formats'
*/
sourceFormatsForm.get = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: sourceFormats.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Api\RepurposeController::sourceFormats
* @see app/Http/Controllers/Api/RepurposeController.php:113
* @route '/api/repurpose-source-formats'
*/
sourceFormatsForm.head = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: sourceFormats.url({
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'HEAD',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'get',
})

sourceFormats.form = sourceFormatsForm

/**
* @see \App\Http\Controllers\Api\RepurposeController::index
* @see app/Http/Controllers/Api/RepurposeController.php:29
* @route '/api/repurposes'
*/
export const index = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: index.url(options),
    method: 'get',
})

index.definition = {
    methods: ["get","head"],
    url: '/api/repurposes',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\Api\RepurposeController::index
* @see app/Http/Controllers/Api/RepurposeController.php:29
* @route '/api/repurposes'
*/
index.url = (options?: RouteQueryOptions) => {
    return index.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\Api\RepurposeController::index
* @see app/Http/Controllers/Api/RepurposeController.php:29
* @route '/api/repurposes'
*/
index.get = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: index.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Api\RepurposeController::index
* @see app/Http/Controllers/Api/RepurposeController.php:29
* @route '/api/repurposes'
*/
index.head = (options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: index.url(options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\Api\RepurposeController::index
* @see app/Http/Controllers/Api/RepurposeController.php:29
* @route '/api/repurposes'
*/
const indexForm = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: index.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Api\RepurposeController::index
* @see app/Http/Controllers/Api/RepurposeController.php:29
* @route '/api/repurposes'
*/
indexForm.get = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: index.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Api\RepurposeController::index
* @see app/Http/Controllers/Api/RepurposeController.php:29
* @route '/api/repurposes'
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
* @see \App\Http\Controllers\Api\RepurposeController::store
* @see app/Http/Controllers/Api/RepurposeController.php:38
* @route '/api/repurposes'
*/
export const store = (options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: store.url(options),
    method: 'post',
})

store.definition = {
    methods: ["post"],
    url: '/api/repurposes',
} satisfies RouteDefinition<["post"]>

/**
* @see \App\Http\Controllers\Api\RepurposeController::store
* @see app/Http/Controllers/Api/RepurposeController.php:38
* @route '/api/repurposes'
*/
store.url = (options?: RouteQueryOptions) => {
    return store.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\Api\RepurposeController::store
* @see app/Http/Controllers/Api/RepurposeController.php:38
* @route '/api/repurposes'
*/
store.post = (options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: store.url(options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\Api\RepurposeController::store
* @see app/Http/Controllers/Api/RepurposeController.php:38
* @route '/api/repurposes'
*/
const storeForm = (options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: store.url(options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\Api\RepurposeController::store
* @see app/Http/Controllers/Api/RepurposeController.php:38
* @route '/api/repurposes'
*/
storeForm.post = (options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: store.url(options),
    method: 'post',
})

store.form = storeForm

/**
* @see \App\Http\Controllers\Api\RepurposeController::show
* @see app/Http/Controllers/Api/RepurposeController.php:53
* @route '/api/repurposes/{repurpose}'
*/
export const show = (args: { repurpose: string | number | { id: string | number } } | [repurpose: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: show.url(args, options),
    method: 'get',
})

show.definition = {
    methods: ["get","head"],
    url: '/api/repurposes/{repurpose}',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\Api\RepurposeController::show
* @see app/Http/Controllers/Api/RepurposeController.php:53
* @route '/api/repurposes/{repurpose}'
*/
show.url = (args: { repurpose: string | number | { id: string | number } } | [repurpose: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions) => {
    if (typeof args === 'string' || typeof args === 'number') {
        args = { repurpose: args }
    }

    if (typeof args === 'object' && !Array.isArray(args) && 'id' in args) {
        args = { repurpose: args.id }
    }

    if (Array.isArray(args)) {
        args = {
            repurpose: args[0],
        }
    }

    args = applyUrlDefaults(args)

    const parsedArgs = {
        repurpose: typeof args.repurpose === 'object'
        ? args.repurpose.id
        : args.repurpose,
    }

    return show.definition.url
            .replace('{repurpose}', parsedArgs.repurpose.toString())
            .replace(/\/+$/, '') + queryParams(options)
}

/**
* @see \App\Http\Controllers\Api\RepurposeController::show
* @see app/Http/Controllers/Api/RepurposeController.php:53
* @route '/api/repurposes/{repurpose}'
*/
show.get = (args: { repurpose: string | number | { id: string | number } } | [repurpose: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: show.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Api\RepurposeController::show
* @see app/Http/Controllers/Api/RepurposeController.php:53
* @route '/api/repurposes/{repurpose}'
*/
show.head = (args: { repurpose: string | number | { id: string | number } } | [repurpose: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: show.url(args, options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\Api\RepurposeController::show
* @see app/Http/Controllers/Api/RepurposeController.php:53
* @route '/api/repurposes/{repurpose}'
*/
const showForm = (args: { repurpose: string | number | { id: string | number } } | [repurpose: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: show.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Api\RepurposeController::show
* @see app/Http/Controllers/Api/RepurposeController.php:53
* @route '/api/repurposes/{repurpose}'
*/
showForm.get = (args: { repurpose: string | number | { id: string | number } } | [repurpose: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: show.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Api\RepurposeController::show
* @see app/Http/Controllers/Api/RepurposeController.php:53
* @route '/api/repurposes/{repurpose}'
*/
showForm.head = (args: { repurpose: string | number | { id: string | number } } | [repurpose: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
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
* @see \App\Http\Controllers\Api\RepurposeController::update
* @see app/Http/Controllers/Api/RepurposeController.php:60
* @route '/api/repurposes/{repurpose}'
*/
export const update = (args: { repurpose: string | number | { id: string | number } } | [repurpose: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'put'> => ({
    url: update.url(args, options),
    method: 'put',
})

update.definition = {
    methods: ["put"],
    url: '/api/repurposes/{repurpose}',
} satisfies RouteDefinition<["put"]>

/**
* @see \App\Http\Controllers\Api\RepurposeController::update
* @see app/Http/Controllers/Api/RepurposeController.php:60
* @route '/api/repurposes/{repurpose}'
*/
update.url = (args: { repurpose: string | number | { id: string | number } } | [repurpose: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions) => {
    if (typeof args === 'string' || typeof args === 'number') {
        args = { repurpose: args }
    }

    if (typeof args === 'object' && !Array.isArray(args) && 'id' in args) {
        args = { repurpose: args.id }
    }

    if (Array.isArray(args)) {
        args = {
            repurpose: args[0],
        }
    }

    args = applyUrlDefaults(args)

    const parsedArgs = {
        repurpose: typeof args.repurpose === 'object'
        ? args.repurpose.id
        : args.repurpose,
    }

    return update.definition.url
            .replace('{repurpose}', parsedArgs.repurpose.toString())
            .replace(/\/+$/, '') + queryParams(options)
}

/**
* @see \App\Http\Controllers\Api\RepurposeController::update
* @see app/Http/Controllers/Api/RepurposeController.php:60
* @route '/api/repurposes/{repurpose}'
*/
update.put = (args: { repurpose: string | number | { id: string | number } } | [repurpose: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'put'> => ({
    url: update.url(args, options),
    method: 'put',
})

/**
* @see \App\Http\Controllers\Api\RepurposeController::update
* @see app/Http/Controllers/Api/RepurposeController.php:60
* @route '/api/repurposes/{repurpose}'
*/
const updateForm = (args: { repurpose: string | number | { id: string | number } } | [repurpose: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: update.url(args, {
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'PUT',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'post',
})

/**
* @see \App\Http\Controllers\Api\RepurposeController::update
* @see app/Http/Controllers/Api/RepurposeController.php:60
* @route '/api/repurposes/{repurpose}'
*/
updateForm.put = (args: { repurpose: string | number | { id: string | number } } | [repurpose: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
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
* @see \App\Http\Controllers\Api\RepurposeController::items
* @see app/Http/Controllers/Api/RepurposeController.php:104
* @route '/api/repurposes/{repurpose}/items'
*/
export const items = (args: { repurpose: string | number | { id: string | number } } | [repurpose: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: items.url(args, options),
    method: 'get',
})

items.definition = {
    methods: ["get","head"],
    url: '/api/repurposes/{repurpose}/items',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\Api\RepurposeController::items
* @see app/Http/Controllers/Api/RepurposeController.php:104
* @route '/api/repurposes/{repurpose}/items'
*/
items.url = (args: { repurpose: string | number | { id: string | number } } | [repurpose: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions) => {
    if (typeof args === 'string' || typeof args === 'number') {
        args = { repurpose: args }
    }

    if (typeof args === 'object' && !Array.isArray(args) && 'id' in args) {
        args = { repurpose: args.id }
    }

    if (Array.isArray(args)) {
        args = {
            repurpose: args[0],
        }
    }

    args = applyUrlDefaults(args)

    const parsedArgs = {
        repurpose: typeof args.repurpose === 'object'
        ? args.repurpose.id
        : args.repurpose,
    }

    return items.definition.url
            .replace('{repurpose}', parsedArgs.repurpose.toString())
            .replace(/\/+$/, '') + queryParams(options)
}

/**
* @see \App\Http\Controllers\Api\RepurposeController::items
* @see app/Http/Controllers/Api/RepurposeController.php:104
* @route '/api/repurposes/{repurpose}/items'
*/
items.get = (args: { repurpose: string | number | { id: string | number } } | [repurpose: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: items.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Api\RepurposeController::items
* @see app/Http/Controllers/Api/RepurposeController.php:104
* @route '/api/repurposes/{repurpose}/items'
*/
items.head = (args: { repurpose: string | number | { id: string | number } } | [repurpose: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: items.url(args, options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\Api\RepurposeController::items
* @see app/Http/Controllers/Api/RepurposeController.php:104
* @route '/api/repurposes/{repurpose}/items'
*/
const itemsForm = (args: { repurpose: string | number | { id: string | number } } | [repurpose: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: items.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Api\RepurposeController::items
* @see app/Http/Controllers/Api/RepurposeController.php:104
* @route '/api/repurposes/{repurpose}/items'
*/
itemsForm.get = (args: { repurpose: string | number | { id: string | number } } | [repurpose: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: items.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Api\RepurposeController::items
* @see app/Http/Controllers/Api/RepurposeController.php:104
* @route '/api/repurposes/{repurpose}/items'
*/
itemsForm.head = (args: { repurpose: string | number | { id: string | number } } | [repurpose: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: items.url(args, {
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'HEAD',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'get',
})

items.form = itemsForm

/**
* @see \App\Http\Controllers\Api\RepurposeController::activate
* @see app/Http/Controllers/Api/RepurposeController.php:67
* @route '/api/repurposes/{repurpose}/activate'
*/
export const activate = (args: { repurpose: string | number | { id: string | number } } | [repurpose: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: activate.url(args, options),
    method: 'post',
})

activate.definition = {
    methods: ["post"],
    url: '/api/repurposes/{repurpose}/activate',
} satisfies RouteDefinition<["post"]>

/**
* @see \App\Http\Controllers\Api\RepurposeController::activate
* @see app/Http/Controllers/Api/RepurposeController.php:67
* @route '/api/repurposes/{repurpose}/activate'
*/
activate.url = (args: { repurpose: string | number | { id: string | number } } | [repurpose: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions) => {
    if (typeof args === 'string' || typeof args === 'number') {
        args = { repurpose: args }
    }

    if (typeof args === 'object' && !Array.isArray(args) && 'id' in args) {
        args = { repurpose: args.id }
    }

    if (Array.isArray(args)) {
        args = {
            repurpose: args[0],
        }
    }

    args = applyUrlDefaults(args)

    const parsedArgs = {
        repurpose: typeof args.repurpose === 'object'
        ? args.repurpose.id
        : args.repurpose,
    }

    return activate.definition.url
            .replace('{repurpose}', parsedArgs.repurpose.toString())
            .replace(/\/+$/, '') + queryParams(options)
}

/**
* @see \App\Http\Controllers\Api\RepurposeController::activate
* @see app/Http/Controllers/Api/RepurposeController.php:67
* @route '/api/repurposes/{repurpose}/activate'
*/
activate.post = (args: { repurpose: string | number | { id: string | number } } | [repurpose: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: activate.url(args, options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\Api\RepurposeController::activate
* @see app/Http/Controllers/Api/RepurposeController.php:67
* @route '/api/repurposes/{repurpose}/activate'
*/
const activateForm = (args: { repurpose: string | number | { id: string | number } } | [repurpose: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: activate.url(args, options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\Api\RepurposeController::activate
* @see app/Http/Controllers/Api/RepurposeController.php:67
* @route '/api/repurposes/{repurpose}/activate'
*/
activateForm.post = (args: { repurpose: string | number | { id: string | number } } | [repurpose: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: activate.url(args, options),
    method: 'post',
})

activate.form = activateForm

/**
* @see \App\Http\Controllers\Api\RepurposeController::pause
* @see app/Http/Controllers/Api/RepurposeController.php:74
* @route '/api/repurposes/{repurpose}/pause'
*/
export const pause = (args: { repurpose: string | number | { id: string | number } } | [repurpose: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: pause.url(args, options),
    method: 'post',
})

pause.definition = {
    methods: ["post"],
    url: '/api/repurposes/{repurpose}/pause',
} satisfies RouteDefinition<["post"]>

/**
* @see \App\Http\Controllers\Api\RepurposeController::pause
* @see app/Http/Controllers/Api/RepurposeController.php:74
* @route '/api/repurposes/{repurpose}/pause'
*/
pause.url = (args: { repurpose: string | number | { id: string | number } } | [repurpose: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions) => {
    if (typeof args === 'string' || typeof args === 'number') {
        args = { repurpose: args }
    }

    if (typeof args === 'object' && !Array.isArray(args) && 'id' in args) {
        args = { repurpose: args.id }
    }

    if (Array.isArray(args)) {
        args = {
            repurpose: args[0],
        }
    }

    args = applyUrlDefaults(args)

    const parsedArgs = {
        repurpose: typeof args.repurpose === 'object'
        ? args.repurpose.id
        : args.repurpose,
    }

    return pause.definition.url
            .replace('{repurpose}', parsedArgs.repurpose.toString())
            .replace(/\/+$/, '') + queryParams(options)
}

/**
* @see \App\Http\Controllers\Api\RepurposeController::pause
* @see app/Http/Controllers/Api/RepurposeController.php:74
* @route '/api/repurposes/{repurpose}/pause'
*/
pause.post = (args: { repurpose: string | number | { id: string | number } } | [repurpose: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: pause.url(args, options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\Api\RepurposeController::pause
* @see app/Http/Controllers/Api/RepurposeController.php:74
* @route '/api/repurposes/{repurpose}/pause'
*/
const pauseForm = (args: { repurpose: string | number | { id: string | number } } | [repurpose: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: pause.url(args, options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\Api\RepurposeController::pause
* @see app/Http/Controllers/Api/RepurposeController.php:74
* @route '/api/repurposes/{repurpose}/pause'
*/
pauseForm.post = (args: { repurpose: string | number | { id: string | number } } | [repurpose: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: pause.url(args, options),
    method: 'post',
})

pause.form = pauseForm

/**
* @see \App\Http\Controllers\Api\RepurposeController::resume
* @see app/Http/Controllers/Api/RepurposeController.php:81
* @route '/api/repurposes/{repurpose}/resume'
*/
export const resume = (args: { repurpose: string | number | { id: string | number } } | [repurpose: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: resume.url(args, options),
    method: 'post',
})

resume.definition = {
    methods: ["post"],
    url: '/api/repurposes/{repurpose}/resume',
} satisfies RouteDefinition<["post"]>

/**
* @see \App\Http\Controllers\Api\RepurposeController::resume
* @see app/Http/Controllers/Api/RepurposeController.php:81
* @route '/api/repurposes/{repurpose}/resume'
*/
resume.url = (args: { repurpose: string | number | { id: string | number } } | [repurpose: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions) => {
    if (typeof args === 'string' || typeof args === 'number') {
        args = { repurpose: args }
    }

    if (typeof args === 'object' && !Array.isArray(args) && 'id' in args) {
        args = { repurpose: args.id }
    }

    if (Array.isArray(args)) {
        args = {
            repurpose: args[0],
        }
    }

    args = applyUrlDefaults(args)

    const parsedArgs = {
        repurpose: typeof args.repurpose === 'object'
        ? args.repurpose.id
        : args.repurpose,
    }

    return resume.definition.url
            .replace('{repurpose}', parsedArgs.repurpose.toString())
            .replace(/\/+$/, '') + queryParams(options)
}

/**
* @see \App\Http\Controllers\Api\RepurposeController::resume
* @see app/Http/Controllers/Api/RepurposeController.php:81
* @route '/api/repurposes/{repurpose}/resume'
*/
resume.post = (args: { repurpose: string | number | { id: string | number } } | [repurpose: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: resume.url(args, options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\Api\RepurposeController::resume
* @see app/Http/Controllers/Api/RepurposeController.php:81
* @route '/api/repurposes/{repurpose}/resume'
*/
const resumeForm = (args: { repurpose: string | number | { id: string | number } } | [repurpose: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: resume.url(args, options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\Api\RepurposeController::resume
* @see app/Http/Controllers/Api/RepurposeController.php:81
* @route '/api/repurposes/{repurpose}/resume'
*/
resumeForm.post = (args: { repurpose: string | number | { id: string | number } } | [repurpose: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: resume.url(args, options),
    method: 'post',
})

resume.form = resumeForm

/**
* @see \App\Http\Controllers\Api\RepurposeController::disable
* @see app/Http/Controllers/Api/RepurposeController.php:88
* @route '/api/repurposes/{repurpose}/disable'
*/
export const disable = (args: { repurpose: string | number | { id: string | number } } | [repurpose: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: disable.url(args, options),
    method: 'post',
})

disable.definition = {
    methods: ["post"],
    url: '/api/repurposes/{repurpose}/disable',
} satisfies RouteDefinition<["post"]>

/**
* @see \App\Http\Controllers\Api\RepurposeController::disable
* @see app/Http/Controllers/Api/RepurposeController.php:88
* @route '/api/repurposes/{repurpose}/disable'
*/
disable.url = (args: { repurpose: string | number | { id: string | number } } | [repurpose: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions) => {
    if (typeof args === 'string' || typeof args === 'number') {
        args = { repurpose: args }
    }

    if (typeof args === 'object' && !Array.isArray(args) && 'id' in args) {
        args = { repurpose: args.id }
    }

    if (Array.isArray(args)) {
        args = {
            repurpose: args[0],
        }
    }

    args = applyUrlDefaults(args)

    const parsedArgs = {
        repurpose: typeof args.repurpose === 'object'
        ? args.repurpose.id
        : args.repurpose,
    }

    return disable.definition.url
            .replace('{repurpose}', parsedArgs.repurpose.toString())
            .replace(/\/+$/, '') + queryParams(options)
}

/**
* @see \App\Http\Controllers\Api\RepurposeController::disable
* @see app/Http/Controllers/Api/RepurposeController.php:88
* @route '/api/repurposes/{repurpose}/disable'
*/
disable.post = (args: { repurpose: string | number | { id: string | number } } | [repurpose: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: disable.url(args, options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\Api\RepurposeController::disable
* @see app/Http/Controllers/Api/RepurposeController.php:88
* @route '/api/repurposes/{repurpose}/disable'
*/
const disableForm = (args: { repurpose: string | number | { id: string | number } } | [repurpose: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: disable.url(args, options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\Api\RepurposeController::disable
* @see app/Http/Controllers/Api/RepurposeController.php:88
* @route '/api/repurposes/{repurpose}/disable'
*/
disableForm.post = (args: { repurpose: string | number | { id: string | number } } | [repurpose: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: disable.url(args, options),
    method: 'post',
})

disable.form = disableForm

/**
* @see \App\Http\Controllers\Api\RepurposeController::destroy
* @see app/Http/Controllers/Api/RepurposeController.php:95
* @route '/api/repurposes/{repurpose}'
*/
export const destroy = (args: { repurpose: string | number | { id: string | number } } | [repurpose: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'delete'> => ({
    url: destroy.url(args, options),
    method: 'delete',
})

destroy.definition = {
    methods: ["delete"],
    url: '/api/repurposes/{repurpose}',
} satisfies RouteDefinition<["delete"]>

/**
* @see \App\Http\Controllers\Api\RepurposeController::destroy
* @see app/Http/Controllers/Api/RepurposeController.php:95
* @route '/api/repurposes/{repurpose}'
*/
destroy.url = (args: { repurpose: string | number | { id: string | number } } | [repurpose: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions) => {
    if (typeof args === 'string' || typeof args === 'number') {
        args = { repurpose: args }
    }

    if (typeof args === 'object' && !Array.isArray(args) && 'id' in args) {
        args = { repurpose: args.id }
    }

    if (Array.isArray(args)) {
        args = {
            repurpose: args[0],
        }
    }

    args = applyUrlDefaults(args)

    const parsedArgs = {
        repurpose: typeof args.repurpose === 'object'
        ? args.repurpose.id
        : args.repurpose,
    }

    return destroy.definition.url
            .replace('{repurpose}', parsedArgs.repurpose.toString())
            .replace(/\/+$/, '') + queryParams(options)
}

/**
* @see \App\Http\Controllers\Api\RepurposeController::destroy
* @see app/Http/Controllers/Api/RepurposeController.php:95
* @route '/api/repurposes/{repurpose}'
*/
destroy.delete = (args: { repurpose: string | number | { id: string | number } } | [repurpose: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'delete'> => ({
    url: destroy.url(args, options),
    method: 'delete',
})

/**
* @see \App\Http\Controllers\Api\RepurposeController::destroy
* @see app/Http/Controllers/Api/RepurposeController.php:95
* @route '/api/repurposes/{repurpose}'
*/
const destroyForm = (args: { repurpose: string | number | { id: string | number } } | [repurpose: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: destroy.url(args, {
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'DELETE',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'post',
})

/**
* @see \App\Http\Controllers\Api\RepurposeController::destroy
* @see app/Http/Controllers/Api/RepurposeController.php:95
* @route '/api/repurposes/{repurpose}'
*/
destroyForm.delete = (args: { repurpose: string | number | { id: string | number } } | [repurpose: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: destroy.url(args, {
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'DELETE',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'post',
})

destroy.form = destroyForm

const RepurposeController = { sourceFormats, index, store, show, update, items, activate, pause, resume, disable, destroy }

export default RepurposeController
import { queryParams, type RouteQueryOptions, type RouteDefinition, type RouteFormDefinition, applyUrlDefaults } from './../../../../wayfinder'
import mentionables from './mentionables'
import reactions from './reactions'
/**
* @see \App\Http\Controllers\App\PostNoteController::store
* @see app/Http/Controllers/App/PostNoteController.php:20
* @route '/posts/{post}/notes'
*/
export const store = (args: { post: string | number | { id: string | number } } | [post: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: store.url(args, options),
    method: 'post',
})

store.definition = {
    methods: ["post"],
    url: '/posts/{post}/notes',
} satisfies RouteDefinition<["post"]>

/**
* @see \App\Http\Controllers\App\PostNoteController::store
* @see app/Http/Controllers/App/PostNoteController.php:20
* @route '/posts/{post}/notes'
*/
store.url = (args: { post: string | number | { id: string | number } } | [post: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions) => {
    if (typeof args === 'string' || typeof args === 'number') {
        args = { post: args }
    }

    if (typeof args === 'object' && !Array.isArray(args) && 'id' in args) {
        args = { post: args.id }
    }

    if (Array.isArray(args)) {
        args = {
            post: args[0],
        }
    }

    args = applyUrlDefaults(args)

    const parsedArgs = {
        post: typeof args.post === 'object'
        ? args.post.id
        : args.post,
    }

    return store.definition.url
            .replace('{post}', parsedArgs.post.toString())
            .replace(/\/+$/, '') + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\PostNoteController::store
* @see app/Http/Controllers/App/PostNoteController.php:20
* @route '/posts/{post}/notes'
*/
store.post = (args: { post: string | number | { id: string | number } } | [post: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: store.url(args, options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\PostNoteController::store
* @see app/Http/Controllers/App/PostNoteController.php:20
* @route '/posts/{post}/notes'
*/
const storeForm = (args: { post: string | number | { id: string | number } } | [post: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: store.url(args, options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\PostNoteController::store
* @see app/Http/Controllers/App/PostNoteController.php:20
* @route '/posts/{post}/notes'
*/
storeForm.post = (args: { post: string | number | { id: string | number } } | [post: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: store.url(args, options),
    method: 'post',
})

store.form = storeForm

/**
* @see \App\Http\Controllers\App\PostNoteController::show
* @see app/Http/Controllers/App/PostNoteController.php:29
* @route '/posts/{post}/notes/{note}'
*/
export const show = (args: { post: string | number | { id: string | number }, note: string | number | { id: string | number } } | [post: string | number | { id: string | number }, note: string | number | { id: string | number } ], options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: show.url(args, options),
    method: 'get',
})

show.definition = {
    methods: ["get","head"],
    url: '/posts/{post}/notes/{note}',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\App\PostNoteController::show
* @see app/Http/Controllers/App/PostNoteController.php:29
* @route '/posts/{post}/notes/{note}'
*/
show.url = (args: { post: string | number | { id: string | number }, note: string | number | { id: string | number } } | [post: string | number | { id: string | number }, note: string | number | { id: string | number } ], options?: RouteQueryOptions) => {
    if (Array.isArray(args)) {
        args = {
            post: args[0],
            note: args[1],
        }
    }

    args = applyUrlDefaults(args)

    const parsedArgs = {
        post: typeof args.post === 'object'
        ? args.post.id
        : args.post,
        note: typeof args.note === 'object'
        ? args.note.id
        : args.note,
    }

    return show.definition.url
            .replace('{post}', parsedArgs.post.toString())
            .replace('{note}', parsedArgs.note.toString())
            .replace(/\/+$/, '') + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\PostNoteController::show
* @see app/Http/Controllers/App/PostNoteController.php:29
* @route '/posts/{post}/notes/{note}'
*/
show.get = (args: { post: string | number | { id: string | number }, note: string | number | { id: string | number } } | [post: string | number | { id: string | number }, note: string | number | { id: string | number } ], options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: show.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\PostNoteController::show
* @see app/Http/Controllers/App/PostNoteController.php:29
* @route '/posts/{post}/notes/{note}'
*/
show.head = (args: { post: string | number | { id: string | number }, note: string | number | { id: string | number } } | [post: string | number | { id: string | number }, note: string | number | { id: string | number } ], options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: show.url(args, options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\App\PostNoteController::show
* @see app/Http/Controllers/App/PostNoteController.php:29
* @route '/posts/{post}/notes/{note}'
*/
const showForm = (args: { post: string | number | { id: string | number }, note: string | number | { id: string | number } } | [post: string | number | { id: string | number }, note: string | number | { id: string | number } ], options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: show.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\PostNoteController::show
* @see app/Http/Controllers/App/PostNoteController.php:29
* @route '/posts/{post}/notes/{note}'
*/
showForm.get = (args: { post: string | number | { id: string | number }, note: string | number | { id: string | number } } | [post: string | number | { id: string | number }, note: string | number | { id: string | number } ], options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: show.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\PostNoteController::show
* @see app/Http/Controllers/App/PostNoteController.php:29
* @route '/posts/{post}/notes/{note}'
*/
showForm.head = (args: { post: string | number | { id: string | number }, note: string | number | { id: string | number } } | [post: string | number | { id: string | number }, note: string | number | { id: string | number } ], options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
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
* @see \App\Http\Controllers\App\PostNoteController::update
* @see app/Http/Controllers/App/PostNoteController.php:38
* @route '/posts/{post}/notes/{note}'
*/
export const update = (args: { post: string | number | { id: string | number }, note: string | number | { id: string | number } } | [post: string | number | { id: string | number }, note: string | number | { id: string | number } ], options?: RouteQueryOptions): RouteDefinition<'put'> => ({
    url: update.url(args, options),
    method: 'put',
})

update.definition = {
    methods: ["put"],
    url: '/posts/{post}/notes/{note}',
} satisfies RouteDefinition<["put"]>

/**
* @see \App\Http\Controllers\App\PostNoteController::update
* @see app/Http/Controllers/App/PostNoteController.php:38
* @route '/posts/{post}/notes/{note}'
*/
update.url = (args: { post: string | number | { id: string | number }, note: string | number | { id: string | number } } | [post: string | number | { id: string | number }, note: string | number | { id: string | number } ], options?: RouteQueryOptions) => {
    if (Array.isArray(args)) {
        args = {
            post: args[0],
            note: args[1],
        }
    }

    args = applyUrlDefaults(args)

    const parsedArgs = {
        post: typeof args.post === 'object'
        ? args.post.id
        : args.post,
        note: typeof args.note === 'object'
        ? args.note.id
        : args.note,
    }

    return update.definition.url
            .replace('{post}', parsedArgs.post.toString())
            .replace('{note}', parsedArgs.note.toString())
            .replace(/\/+$/, '') + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\PostNoteController::update
* @see app/Http/Controllers/App/PostNoteController.php:38
* @route '/posts/{post}/notes/{note}'
*/
update.put = (args: { post: string | number | { id: string | number }, note: string | number | { id: string | number } } | [post: string | number | { id: string | number }, note: string | number | { id: string | number } ], options?: RouteQueryOptions): RouteDefinition<'put'> => ({
    url: update.url(args, options),
    method: 'put',
})

/**
* @see \App\Http\Controllers\App\PostNoteController::update
* @see app/Http/Controllers/App/PostNoteController.php:38
* @route '/posts/{post}/notes/{note}'
*/
const updateForm = (args: { post: string | number | { id: string | number }, note: string | number | { id: string | number } } | [post: string | number | { id: string | number }, note: string | number | { id: string | number } ], options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: update.url(args, {
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'PUT',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\PostNoteController::update
* @see app/Http/Controllers/App/PostNoteController.php:38
* @route '/posts/{post}/notes/{note}'
*/
updateForm.put = (args: { post: string | number | { id: string | number }, note: string | number | { id: string | number } } | [post: string | number | { id: string | number }, note: string | number | { id: string | number } ], options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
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
* @see \App\Http\Controllers\App\PostNoteController::destroy
* @see app/Http/Controllers/App/PostNoteController.php:48
* @route '/posts/{post}/notes/{note}'
*/
export const destroy = (args: { post: string | number | { id: string | number }, note: string | number | { id: string | number } } | [post: string | number | { id: string | number }, note: string | number | { id: string | number } ], options?: RouteQueryOptions): RouteDefinition<'delete'> => ({
    url: destroy.url(args, options),
    method: 'delete',
})

destroy.definition = {
    methods: ["delete"],
    url: '/posts/{post}/notes/{note}',
} satisfies RouteDefinition<["delete"]>

/**
* @see \App\Http\Controllers\App\PostNoteController::destroy
* @see app/Http/Controllers/App/PostNoteController.php:48
* @route '/posts/{post}/notes/{note}'
*/
destroy.url = (args: { post: string | number | { id: string | number }, note: string | number | { id: string | number } } | [post: string | number | { id: string | number }, note: string | number | { id: string | number } ], options?: RouteQueryOptions) => {
    if (Array.isArray(args)) {
        args = {
            post: args[0],
            note: args[1],
        }
    }

    args = applyUrlDefaults(args)

    const parsedArgs = {
        post: typeof args.post === 'object'
        ? args.post.id
        : args.post,
        note: typeof args.note === 'object'
        ? args.note.id
        : args.note,
    }

    return destroy.definition.url
            .replace('{post}', parsedArgs.post.toString())
            .replace('{note}', parsedArgs.note.toString())
            .replace(/\/+$/, '') + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\PostNoteController::destroy
* @see app/Http/Controllers/App/PostNoteController.php:48
* @route '/posts/{post}/notes/{note}'
*/
destroy.delete = (args: { post: string | number | { id: string | number }, note: string | number | { id: string | number } } | [post: string | number | { id: string | number }, note: string | number | { id: string | number } ], options?: RouteQueryOptions): RouteDefinition<'delete'> => ({
    url: destroy.url(args, options),
    method: 'delete',
})

/**
* @see \App\Http\Controllers\App\PostNoteController::destroy
* @see app/Http/Controllers/App/PostNoteController.php:48
* @route '/posts/{post}/notes/{note}'
*/
const destroyForm = (args: { post: string | number | { id: string | number }, note: string | number | { id: string | number } } | [post: string | number | { id: string | number }, note: string | number | { id: string | number } ], options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: destroy.url(args, {
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'DELETE',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\PostNoteController::destroy
* @see app/Http/Controllers/App/PostNoteController.php:48
* @route '/posts/{post}/notes/{note}'
*/
destroyForm.delete = (args: { post: string | number | { id: string | number }, note: string | number | { id: string | number } } | [post: string | number | { id: string | number }, note: string | number | { id: string | number } ], options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: destroy.url(args, {
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'DELETE',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'post',
})

destroy.form = destroyForm

const notes = {
    mentionables: Object.assign(mentionables, mentionables),
    store: Object.assign(store, store),
    show: Object.assign(show, show),
    update: Object.assign(update, update),
    destroy: Object.assign(destroy, destroy),
    reactions: Object.assign(reactions, reactions),
}

export default notes
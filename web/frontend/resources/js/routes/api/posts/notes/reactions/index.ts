import { queryParams, type RouteQueryOptions, type RouteDefinition, type RouteFormDefinition, applyUrlDefaults } from './../../../../../wayfinder'
/**
* @see \App\Http\Controllers\Api\PostNoteReactionController::update
* @see app/Http/Controllers/Api/PostNoteReactionController.php:17
* @route '/api/posts/{post}/notes/{note}/reactions'
*/
export const update = (args: { post: string | number | { id: string | number }, note: string | number | { id: string | number } } | [post: string | number | { id: string | number }, note: string | number | { id: string | number } ], options?: RouteQueryOptions): RouteDefinition<'put'> => ({
    url: update.url(args, options),
    method: 'put',
})

update.definition = {
    methods: ["put"],
    url: '/api/posts/{post}/notes/{note}/reactions',
} satisfies RouteDefinition<["put"]>

/**
* @see \App\Http\Controllers\Api\PostNoteReactionController::update
* @see app/Http/Controllers/Api/PostNoteReactionController.php:17
* @route '/api/posts/{post}/notes/{note}/reactions'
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
* @see \App\Http\Controllers\Api\PostNoteReactionController::update
* @see app/Http/Controllers/Api/PostNoteReactionController.php:17
* @route '/api/posts/{post}/notes/{note}/reactions'
*/
update.put = (args: { post: string | number | { id: string | number }, note: string | number | { id: string | number } } | [post: string | number | { id: string | number }, note: string | number | { id: string | number } ], options?: RouteQueryOptions): RouteDefinition<'put'> => ({
    url: update.url(args, options),
    method: 'put',
})

/**
* @see \App\Http\Controllers\Api\PostNoteReactionController::update
* @see app/Http/Controllers/Api/PostNoteReactionController.php:17
* @route '/api/posts/{post}/notes/{note}/reactions'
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
* @see \App\Http\Controllers\Api\PostNoteReactionController::update
* @see app/Http/Controllers/Api/PostNoteReactionController.php:17
* @route '/api/posts/{post}/notes/{note}/reactions'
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
* @see \App\Http\Controllers\Api\PostNoteReactionController::destroy
* @see app/Http/Controllers/Api/PostNoteReactionController.php:22
* @route '/api/posts/{post}/notes/{note}/reactions'
*/
export const destroy = (args: { post: string | number | { id: string | number }, note: string | number | { id: string | number } } | [post: string | number | { id: string | number }, note: string | number | { id: string | number } ], options?: RouteQueryOptions): RouteDefinition<'delete'> => ({
    url: destroy.url(args, options),
    method: 'delete',
})

destroy.definition = {
    methods: ["delete"],
    url: '/api/posts/{post}/notes/{note}/reactions',
} satisfies RouteDefinition<["delete"]>

/**
* @see \App\Http\Controllers\Api\PostNoteReactionController::destroy
* @see app/Http/Controllers/Api/PostNoteReactionController.php:22
* @route '/api/posts/{post}/notes/{note}/reactions'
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
* @see \App\Http\Controllers\Api\PostNoteReactionController::destroy
* @see app/Http/Controllers/Api/PostNoteReactionController.php:22
* @route '/api/posts/{post}/notes/{note}/reactions'
*/
destroy.delete = (args: { post: string | number | { id: string | number }, note: string | number | { id: string | number } } | [post: string | number | { id: string | number }, note: string | number | { id: string | number } ], options?: RouteQueryOptions): RouteDefinition<'delete'> => ({
    url: destroy.url(args, options),
    method: 'delete',
})

/**
* @see \App\Http\Controllers\Api\PostNoteReactionController::destroy
* @see app/Http/Controllers/Api/PostNoteReactionController.php:22
* @route '/api/posts/{post}/notes/{note}/reactions'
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
* @see \App\Http\Controllers\Api\PostNoteReactionController::destroy
* @see app/Http/Controllers/Api/PostNoteReactionController.php:22
* @route '/api/posts/{post}/notes/{note}/reactions'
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

const reactions = {
    update: Object.assign(update, update),
    destroy: Object.assign(destroy, destroy),
}

export default reactions
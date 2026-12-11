import { queryParams, type RouteQueryOptions, type RouteDefinition, type RouteFormDefinition, applyUrlDefaults } from './../../../wayfinder'
import composer from './composer'
import schedule from './schedule'
import labels from './labels'
import recurrence from './recurrence'
import group from './group'
import ai from './ai'
import notes from './notes'
/**
* @see \App\Http\Controllers\App\PostController::index
* @see app/Http/Controllers/App/PostController.php:33
* @route '/schedule'
*/
export const index = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: index.url(options),
    method: 'get',
})

index.definition = {
    methods: ["get","head"],
    url: '/schedule',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\App\PostController::index
* @see app/Http/Controllers/App/PostController.php:33
* @route '/schedule'
*/
index.url = (options?: RouteQueryOptions) => {
    return index.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\PostController::index
* @see app/Http/Controllers/App/PostController.php:33
* @route '/schedule'
*/
index.get = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: index.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\PostController::index
* @see app/Http/Controllers/App/PostController.php:33
* @route '/schedule'
*/
index.head = (options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: index.url(options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\App\PostController::index
* @see app/Http/Controllers/App/PostController.php:33
* @route '/schedule'
*/
const indexForm = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: index.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\PostController::index
* @see app/Http/Controllers/App/PostController.php:33
* @route '/schedule'
*/
indexForm.get = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: index.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\PostController::index
* @see app/Http/Controllers/App/PostController.php:33
* @route '/schedule'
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
* @see \App\Http\Controllers\App\PostController::board
* @see app/Http/Controllers/App/PostController.php:80
* @route '/schedule/board'
*/
export const board = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: board.url(options),
    method: 'get',
})

board.definition = {
    methods: ["get","head"],
    url: '/schedule/board',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\App\PostController::board
* @see app/Http/Controllers/App/PostController.php:80
* @route '/schedule/board'
*/
board.url = (options?: RouteQueryOptions) => {
    return board.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\PostController::board
* @see app/Http/Controllers/App/PostController.php:80
* @route '/schedule/board'
*/
board.get = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: board.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\PostController::board
* @see app/Http/Controllers/App/PostController.php:80
* @route '/schedule/board'
*/
board.head = (options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: board.url(options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\App\PostController::board
* @see app/Http/Controllers/App/PostController.php:80
* @route '/schedule/board'
*/
const boardForm = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: board.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\PostController::board
* @see app/Http/Controllers/App/PostController.php:80
* @route '/schedule/board'
*/
boardForm.get = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: board.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\PostController::board
* @see app/Http/Controllers/App/PostController.php:80
* @route '/schedule/board'
*/
boardForm.head = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: board.url({
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'HEAD',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'get',
})

board.form = boardForm

/**
* @see \App\Http\Controllers\App\PostController::create
* @see app/Http/Controllers/App/PostController.php:101
* @route '/posts/create'
*/
export const create = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: create.url(options),
    method: 'get',
})

create.definition = {
    methods: ["get","head"],
    url: '/posts/create',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\App\PostController::create
* @see app/Http/Controllers/App/PostController.php:101
* @route '/posts/create'
*/
create.url = (options?: RouteQueryOptions) => {
    return create.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\PostController::create
* @see app/Http/Controllers/App/PostController.php:101
* @route '/posts/create'
*/
create.get = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: create.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\PostController::create
* @see app/Http/Controllers/App/PostController.php:101
* @route '/posts/create'
*/
create.head = (options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: create.url(options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\App\PostController::create
* @see app/Http/Controllers/App/PostController.php:101
* @route '/posts/create'
*/
const createForm = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: create.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\PostController::create
* @see app/Http/Controllers/App/PostController.php:101
* @route '/posts/create'
*/
createForm.get = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: create.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\PostController::create
* @see app/Http/Controllers/App/PostController.php:101
* @route '/posts/create'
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
* @see \App\Http\Controllers\App\PostController::store
* @see app/Http/Controllers/App/PostController.php:110
* @route '/posts'
*/
export const store = (options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: store.url(options),
    method: 'post',
})

store.definition = {
    methods: ["post"],
    url: '/posts',
} satisfies RouteDefinition<["post"]>

/**
* @see \App\Http\Controllers\App\PostController::store
* @see app/Http/Controllers/App/PostController.php:110
* @route '/posts'
*/
store.url = (options?: RouteQueryOptions) => {
    return store.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\PostController::store
* @see app/Http/Controllers/App/PostController.php:110
* @route '/posts'
*/
store.post = (options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: store.url(options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\PostController::store
* @see app/Http/Controllers/App/PostController.php:110
* @route '/posts'
*/
const storeForm = (options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: store.url(options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\PostController::store
* @see app/Http/Controllers/App/PostController.php:110
* @route '/posts'
*/
storeForm.post = (options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: store.url(options),
    method: 'post',
})

store.form = storeForm

/**
* @see \App\Http\Controllers\App\PostController::edit
* @see app/Http/Controllers/App/PostController.php:147
* @route '/posts/{post}/edit'
*/
export const edit = (args: { post: string | number | { id: string | number } } | [post: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: edit.url(args, options),
    method: 'get',
})

edit.definition = {
    methods: ["get","head"],
    url: '/posts/{post}/edit',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\App\PostController::edit
* @see app/Http/Controllers/App/PostController.php:147
* @route '/posts/{post}/edit'
*/
edit.url = (args: { post: string | number | { id: string | number } } | [post: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions) => {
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

    return edit.definition.url
            .replace('{post}', parsedArgs.post.toString())
            .replace(/\/+$/, '') + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\PostController::edit
* @see app/Http/Controllers/App/PostController.php:147
* @route '/posts/{post}/edit'
*/
edit.get = (args: { post: string | number | { id: string | number } } | [post: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: edit.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\PostController::edit
* @see app/Http/Controllers/App/PostController.php:147
* @route '/posts/{post}/edit'
*/
edit.head = (args: { post: string | number | { id: string | number } } | [post: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: edit.url(args, options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\App\PostController::edit
* @see app/Http/Controllers/App/PostController.php:147
* @route '/posts/{post}/edit'
*/
const editForm = (args: { post: string | number | { id: string | number } } | [post: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: edit.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\PostController::edit
* @see app/Http/Controllers/App/PostController.php:147
* @route '/posts/{post}/edit'
*/
editForm.get = (args: { post: string | number | { id: string | number } } | [post: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: edit.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\PostController::edit
* @see app/Http/Controllers/App/PostController.php:147
* @route '/posts/{post}/edit'
*/
editForm.head = (args: { post: string | number | { id: string | number } } | [post: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: edit.url(args, {
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'HEAD',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'get',
})

edit.form = editForm

/**
* @see \App\Http\Controllers\App\PostController::update
* @see app/Http/Controllers/App/PostController.php:167
* @route '/posts/{post}'
*/
export const update = (args: { post: string | number | { id: string | number } } | [post: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'put'> => ({
    url: update.url(args, options),
    method: 'put',
})

update.definition = {
    methods: ["put"],
    url: '/posts/{post}',
} satisfies RouteDefinition<["put"]>

/**
* @see \App\Http\Controllers\App\PostController::update
* @see app/Http/Controllers/App/PostController.php:167
* @route '/posts/{post}'
*/
update.url = (args: { post: string | number | { id: string | number } } | [post: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions) => {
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

    return update.definition.url
            .replace('{post}', parsedArgs.post.toString())
            .replace(/\/+$/, '') + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\PostController::update
* @see app/Http/Controllers/App/PostController.php:167
* @route '/posts/{post}'
*/
update.put = (args: { post: string | number | { id: string | number } } | [post: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'put'> => ({
    url: update.url(args, options),
    method: 'put',
})

/**
* @see \App\Http\Controllers\App\PostController::update
* @see app/Http/Controllers/App/PostController.php:167
* @route '/posts/{post}'
*/
const updateForm = (args: { post: string | number | { id: string | number } } | [post: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: update.url(args, {
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'PUT',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\PostController::update
* @see app/Http/Controllers/App/PostController.php:167
* @route '/posts/{post}'
*/
updateForm.put = (args: { post: string | number | { id: string | number } } | [post: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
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
* @see \App\Http\Controllers\App\PostApprovalController::approve
* @see app/Http/Controllers/App/PostApprovalController.php:16
* @route '/posts/{post}/approve'
*/
export const approve = (args: { post: string | number | { id: string | number } } | [post: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'put'> => ({
    url: approve.url(args, options),
    method: 'put',
})

approve.definition = {
    methods: ["put"],
    url: '/posts/{post}/approve',
} satisfies RouteDefinition<["put"]>

/**
* @see \App\Http\Controllers\App\PostApprovalController::approve
* @see app/Http/Controllers/App/PostApprovalController.php:16
* @route '/posts/{post}/approve'
*/
approve.url = (args: { post: string | number | { id: string | number } } | [post: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions) => {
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

    return approve.definition.url
            .replace('{post}', parsedArgs.post.toString())
            .replace(/\/+$/, '') + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\PostApprovalController::approve
* @see app/Http/Controllers/App/PostApprovalController.php:16
* @route '/posts/{post}/approve'
*/
approve.put = (args: { post: string | number | { id: string | number } } | [post: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'put'> => ({
    url: approve.url(args, options),
    method: 'put',
})

/**
* @see \App\Http\Controllers\App\PostApprovalController::approve
* @see app/Http/Controllers/App/PostApprovalController.php:16
* @route '/posts/{post}/approve'
*/
const approveForm = (args: { post: string | number | { id: string | number } } | [post: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: approve.url(args, {
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'PUT',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\PostApprovalController::approve
* @see app/Http/Controllers/App/PostApprovalController.php:16
* @route '/posts/{post}/approve'
*/
approveForm.put = (args: { post: string | number | { id: string | number } } | [post: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: approve.url(args, {
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'PUT',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'post',
})

approve.form = approveForm

/**
* @see \App\Http\Controllers\App\PostApprovalController::reject
* @see app/Http/Controllers/App/PostApprovalController.php:23
* @route '/posts/{post}/reject'
*/
export const reject = (args: { post: string | number | { id: string | number } } | [post: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'put'> => ({
    url: reject.url(args, options),
    method: 'put',
})

reject.definition = {
    methods: ["put"],
    url: '/posts/{post}/reject',
} satisfies RouteDefinition<["put"]>

/**
* @see \App\Http\Controllers\App\PostApprovalController::reject
* @see app/Http/Controllers/App/PostApprovalController.php:23
* @route '/posts/{post}/reject'
*/
reject.url = (args: { post: string | number | { id: string | number } } | [post: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions) => {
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

    return reject.definition.url
            .replace('{post}', parsedArgs.post.toString())
            .replace(/\/+$/, '') + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\PostApprovalController::reject
* @see app/Http/Controllers/App/PostApprovalController.php:23
* @route '/posts/{post}/reject'
*/
reject.put = (args: { post: string | number | { id: string | number } } | [post: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'put'> => ({
    url: reject.url(args, options),
    method: 'put',
})

/**
* @see \App\Http\Controllers\App\PostApprovalController::reject
* @see app/Http/Controllers/App/PostApprovalController.php:23
* @route '/posts/{post}/reject'
*/
const rejectForm = (args: { post: string | number | { id: string | number } } | [post: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: reject.url(args, {
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'PUT',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\PostApprovalController::reject
* @see app/Http/Controllers/App/PostApprovalController.php:23
* @route '/posts/{post}/reject'
*/
rejectForm.put = (args: { post: string | number | { id: string | number } } | [post: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: reject.url(args, {
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'PUT',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'post',
})

reject.form = rejectForm

/**
* @see \App\Http\Controllers\App\PostController::destroy
* @see app/Http/Controllers/App/PostController.php:193
* @route '/posts/{post}'
*/
export const destroy = (args: { post: string | number | { id: string | number } } | [post: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'delete'> => ({
    url: destroy.url(args, options),
    method: 'delete',
})

destroy.definition = {
    methods: ["delete"],
    url: '/posts/{post}',
} satisfies RouteDefinition<["delete"]>

/**
* @see \App\Http\Controllers\App\PostController::destroy
* @see app/Http/Controllers/App/PostController.php:193
* @route '/posts/{post}'
*/
destroy.url = (args: { post: string | number | { id: string | number } } | [post: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions) => {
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

    return destroy.definition.url
            .replace('{post}', parsedArgs.post.toString())
            .replace(/\/+$/, '') + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\PostController::destroy
* @see app/Http/Controllers/App/PostController.php:193
* @route '/posts/{post}'
*/
destroy.delete = (args: { post: string | number | { id: string | number } } | [post: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'delete'> => ({
    url: destroy.url(args, options),
    method: 'delete',
})

/**
* @see \App\Http\Controllers\App\PostController::destroy
* @see app/Http/Controllers/App/PostController.php:193
* @route '/posts/{post}'
*/
const destroyForm = (args: { post: string | number | { id: string | number } } | [post: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: destroy.url(args, {
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'DELETE',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\PostController::destroy
* @see app/Http/Controllers/App/PostController.php:193
* @route '/posts/{post}'
*/
destroyForm.delete = (args: { post: string | number | { id: string | number } } | [post: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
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
* @see \App\Http\Controllers\App\PostController::duplicate
* @see app/Http/Controllers/App/PostController.php:217
* @route '/posts/{post}/duplicate'
*/
export const duplicate = (args: { post: string | number | { id: string | number } } | [post: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: duplicate.url(args, options),
    method: 'post',
})

duplicate.definition = {
    methods: ["post"],
    url: '/posts/{post}/duplicate',
} satisfies RouteDefinition<["post"]>

/**
* @see \App\Http\Controllers\App\PostController::duplicate
* @see app/Http/Controllers/App/PostController.php:217
* @route '/posts/{post}/duplicate'
*/
duplicate.url = (args: { post: string | number | { id: string | number } } | [post: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions) => {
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

    return duplicate.definition.url
            .replace('{post}', parsedArgs.post.toString())
            .replace(/\/+$/, '') + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\PostController::duplicate
* @see app/Http/Controllers/App/PostController.php:217
* @route '/posts/{post}/duplicate'
*/
duplicate.post = (args: { post: string | number | { id: string | number } } | [post: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: duplicate.url(args, options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\PostController::duplicate
* @see app/Http/Controllers/App/PostController.php:217
* @route '/posts/{post}/duplicate'
*/
const duplicateForm = (args: { post: string | number | { id: string | number } } | [post: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: duplicate.url(args, options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\PostController::duplicate
* @see app/Http/Controllers/App/PostController.php:217
* @route '/posts/{post}/duplicate'
*/
duplicateForm.post = (args: { post: string | number | { id: string | number } } | [post: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: duplicate.url(args, options),
    method: 'post',
})

duplicate.form = duplicateForm

/**
* @see \App\Http\Controllers\App\LinkPreviewController::__invoke
* @see app/Http/Controllers/App/LinkPreviewController.php:15
* @route '/posts/link-preview'
*/
export const linkPreview = (options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: linkPreview.url(options),
    method: 'post',
})

linkPreview.definition = {
    methods: ["post"],
    url: '/posts/link-preview',
} satisfies RouteDefinition<["post"]>

/**
* @see \App\Http\Controllers\App\LinkPreviewController::__invoke
* @see app/Http/Controllers/App/LinkPreviewController.php:15
* @route '/posts/link-preview'
*/
linkPreview.url = (options?: RouteQueryOptions) => {
    return linkPreview.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\LinkPreviewController::__invoke
* @see app/Http/Controllers/App/LinkPreviewController.php:15
* @route '/posts/link-preview'
*/
linkPreview.post = (options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: linkPreview.url(options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\LinkPreviewController::__invoke
* @see app/Http/Controllers/App/LinkPreviewController.php:15
* @route '/posts/link-preview'
*/
const linkPreviewForm = (options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: linkPreview.url(options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\LinkPreviewController::__invoke
* @see app/Http/Controllers/App/LinkPreviewController.php:15
* @route '/posts/link-preview'
*/
linkPreviewForm.post = (options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: linkPreview.url(options),
    method: 'post',
})

linkPreview.form = linkPreviewForm

/**
* @see \App\Http\Controllers\App\LinkPreviewMediaController::__invoke
* @see app/Http/Controllers/App/LinkPreviewMediaController.php:26
* @route '/posts/link-preview/media'
*/
export const linkPreviewMedia = (options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: linkPreviewMedia.url(options),
    method: 'post',
})

linkPreviewMedia.definition = {
    methods: ["post"],
    url: '/posts/link-preview/media',
} satisfies RouteDefinition<["post"]>

/**
* @see \App\Http\Controllers\App\LinkPreviewMediaController::__invoke
* @see app/Http/Controllers/App/LinkPreviewMediaController.php:26
* @route '/posts/link-preview/media'
*/
linkPreviewMedia.url = (options?: RouteQueryOptions) => {
    return linkPreviewMedia.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\LinkPreviewMediaController::__invoke
* @see app/Http/Controllers/App/LinkPreviewMediaController.php:26
* @route '/posts/link-preview/media'
*/
linkPreviewMedia.post = (options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: linkPreviewMedia.url(options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\LinkPreviewMediaController::__invoke
* @see app/Http/Controllers/App/LinkPreviewMediaController.php:26
* @route '/posts/link-preview/media'
*/
const linkPreviewMediaForm = (options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: linkPreviewMedia.url(options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\LinkPreviewMediaController::__invoke
* @see app/Http/Controllers/App/LinkPreviewMediaController.php:26
* @route '/posts/link-preview/media'
*/
linkPreviewMediaForm.post = (options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: linkPreviewMedia.url(options),
    method: 'post',
})

linkPreviewMedia.form = linkPreviewMediaForm

const posts = {
    index: Object.assign(index, index),
    board: Object.assign(board, board),
    composer: Object.assign(composer, composer),
    create: Object.assign(create, create),
    store: Object.assign(store, store),
    edit: Object.assign(edit, edit),
    update: Object.assign(update, update),
    schedule: Object.assign(schedule, schedule),
    approve: Object.assign(approve, approve),
    reject: Object.assign(reject, reject),
    labels: Object.assign(labels, labels),
    recurrence: Object.assign(recurrence, recurrence),
    group: Object.assign(group, group),
    destroy: Object.assign(destroy, destroy),
    duplicate: Object.assign(duplicate, duplicate),
    linkPreview: Object.assign(linkPreview, linkPreview),
    linkPreviewMedia: Object.assign(linkPreviewMedia, linkPreviewMedia),
    ai: Object.assign(ai, ai),
    notes: Object.assign(notes, notes),
}

export default posts
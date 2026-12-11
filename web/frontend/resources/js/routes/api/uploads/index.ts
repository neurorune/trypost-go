import { queryParams, type RouteQueryOptions, type RouteDefinition, type RouteFormDefinition, applyUrlDefaults } from './../../../wayfinder'
/**
* @see \App\Http\Controllers\Api\UploadController::store
* @see app/Http/Controllers/Api/UploadController.php:31
* @route '/api/uploads/{token}'
*/
export const store = (args: { token: string | number } | [token: string | number ] | string | number, options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: store.url(args, options),
    method: 'post',
})

store.definition = {
    methods: ["post"],
    url: '/api/uploads/{token}',
} satisfies RouteDefinition<["post"]>

/**
* @see \App\Http\Controllers\Api\UploadController::store
* @see app/Http/Controllers/Api/UploadController.php:31
* @route '/api/uploads/{token}'
*/
store.url = (args: { token: string | number } | [token: string | number ] | string | number, options?: RouteQueryOptions) => {
    if (typeof args === 'string' || typeof args === 'number') {
        args = { token: args }
    }

    if (Array.isArray(args)) {
        args = {
            token: args[0],
        }
    }

    args = applyUrlDefaults(args)

    const parsedArgs = {
        token: args.token,
    }

    return store.definition.url
            .replace('{token}', parsedArgs.token.toString())
            .replace(/\/+$/, '') + queryParams(options)
}

/**
* @see \App\Http\Controllers\Api\UploadController::store
* @see app/Http/Controllers/Api/UploadController.php:31
* @route '/api/uploads/{token}'
*/
store.post = (args: { token: string | number } | [token: string | number ] | string | number, options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: store.url(args, options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\Api\UploadController::store
* @see app/Http/Controllers/Api/UploadController.php:31
* @route '/api/uploads/{token}'
*/
const storeForm = (args: { token: string | number } | [token: string | number ] | string | number, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: store.url(args, options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\Api\UploadController::store
* @see app/Http/Controllers/Api/UploadController.php:31
* @route '/api/uploads/{token}'
*/
storeForm.post = (args: { token: string | number } | [token: string | number ] | string | number, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: store.url(args, options),
    method: 'post',
})

store.form = storeForm

/**
* @see \App\Http\Controllers\Api\UploadController::create
* @see app/Http/Controllers/Api/UploadController.php:19
* @route '/api/uploads'
*/
export const create = (options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: create.url(options),
    method: 'post',
})

create.definition = {
    methods: ["post"],
    url: '/api/uploads',
} satisfies RouteDefinition<["post"]>

/**
* @see \App\Http\Controllers\Api\UploadController::create
* @see app/Http/Controllers/Api/UploadController.php:19
* @route '/api/uploads'
*/
create.url = (options?: RouteQueryOptions) => {
    return create.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\Api\UploadController::create
* @see app/Http/Controllers/Api/UploadController.php:19
* @route '/api/uploads'
*/
create.post = (options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: create.url(options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\Api\UploadController::create
* @see app/Http/Controllers/Api/UploadController.php:19
* @route '/api/uploads'
*/
const createForm = (options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: create.url(options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\Api\UploadController::create
* @see app/Http/Controllers/Api/UploadController.php:19
* @route '/api/uploads'
*/
createForm.post = (options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: create.url(options),
    method: 'post',
})

create.form = createForm

const uploads = {
    store: Object.assign(store, store),
    create: Object.assign(create, create),
}

export default uploads
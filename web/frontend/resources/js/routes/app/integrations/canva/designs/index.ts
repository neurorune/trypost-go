import { queryParams, type RouteQueryOptions, type RouteDefinition, type RouteFormDefinition } from './../../../../../wayfinder'
/**
* @see \App\Http\Controllers\App\CanvaController::create
* @see app/Http/Controllers/App/CanvaController.php:72
* @route '/integrations/canva/designs/create'
*/
export const create = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: create.url(options),
    method: 'get',
})

create.definition = {
    methods: ["get","head"],
    url: '/integrations/canva/designs/create',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\App\CanvaController::create
* @see app/Http/Controllers/App/CanvaController.php:72
* @route '/integrations/canva/designs/create'
*/
create.url = (options?: RouteQueryOptions) => {
    return create.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\CanvaController::create
* @see app/Http/Controllers/App/CanvaController.php:72
* @route '/integrations/canva/designs/create'
*/
create.get = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: create.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\CanvaController::create
* @see app/Http/Controllers/App/CanvaController.php:72
* @route '/integrations/canva/designs/create'
*/
create.head = (options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: create.url(options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\App\CanvaController::create
* @see app/Http/Controllers/App/CanvaController.php:72
* @route '/integrations/canva/designs/create'
*/
const createForm = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: create.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\CanvaController::create
* @see app/Http/Controllers/App/CanvaController.php:72
* @route '/integrations/canva/designs/create'
*/
createForm.get = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: create.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\CanvaController::create
* @see app/Http/Controllers/App/CanvaController.php:72
* @route '/integrations/canva/designs/create'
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
* @see \App\Http\Controllers\App\CanvaController::edit
* @see app/Http/Controllers/App/CanvaController.php:97
* @route '/integrations/canva/designs/edit'
*/
export const edit = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: edit.url(options),
    method: 'get',
})

edit.definition = {
    methods: ["get","head"],
    url: '/integrations/canva/designs/edit',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\App\CanvaController::edit
* @see app/Http/Controllers/App/CanvaController.php:97
* @route '/integrations/canva/designs/edit'
*/
edit.url = (options?: RouteQueryOptions) => {
    return edit.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\CanvaController::edit
* @see app/Http/Controllers/App/CanvaController.php:97
* @route '/integrations/canva/designs/edit'
*/
edit.get = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: edit.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\CanvaController::edit
* @see app/Http/Controllers/App/CanvaController.php:97
* @route '/integrations/canva/designs/edit'
*/
edit.head = (options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: edit.url(options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\App\CanvaController::edit
* @see app/Http/Controllers/App/CanvaController.php:97
* @route '/integrations/canva/designs/edit'
*/
const editForm = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: edit.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\CanvaController::edit
* @see app/Http/Controllers/App/CanvaController.php:97
* @route '/integrations/canva/designs/edit'
*/
editForm.get = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: edit.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\CanvaController::edit
* @see app/Http/Controllers/App/CanvaController.php:97
* @route '/integrations/canva/designs/edit'
*/
editForm.head = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: edit.url({
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'HEAD',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'get',
})

edit.form = editForm

const designs = {
    create: Object.assign(create, create),
    edit: Object.assign(edit, edit),
}

export default designs
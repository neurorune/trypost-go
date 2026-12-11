import { queryParams, type RouteQueryOptions, type RouteDefinition, type RouteFormDefinition } from './../../../../../wayfinder'
/**
* @see \App\Http\Controllers\App\PostTemplatePickerController::__invoke
* @see app/Http/Controllers/App/PostTemplatePickerController.php:15
* @route '/create/templates/picker'
*/
const PostTemplatePickerController = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: PostTemplatePickerController.url(options),
    method: 'get',
})

PostTemplatePickerController.definition = {
    methods: ["get","head"],
    url: '/create/templates/picker',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\App\PostTemplatePickerController::__invoke
* @see app/Http/Controllers/App/PostTemplatePickerController.php:15
* @route '/create/templates/picker'
*/
PostTemplatePickerController.url = (options?: RouteQueryOptions) => {
    return PostTemplatePickerController.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\PostTemplatePickerController::__invoke
* @see app/Http/Controllers/App/PostTemplatePickerController.php:15
* @route '/create/templates/picker'
*/
PostTemplatePickerController.get = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: PostTemplatePickerController.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\PostTemplatePickerController::__invoke
* @see app/Http/Controllers/App/PostTemplatePickerController.php:15
* @route '/create/templates/picker'
*/
PostTemplatePickerController.head = (options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: PostTemplatePickerController.url(options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\App\PostTemplatePickerController::__invoke
* @see app/Http/Controllers/App/PostTemplatePickerController.php:15
* @route '/create/templates/picker'
*/
const PostTemplatePickerControllerForm = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: PostTemplatePickerController.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\PostTemplatePickerController::__invoke
* @see app/Http/Controllers/App/PostTemplatePickerController.php:15
* @route '/create/templates/picker'
*/
PostTemplatePickerControllerForm.get = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: PostTemplatePickerController.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\PostTemplatePickerController::__invoke
* @see app/Http/Controllers/App/PostTemplatePickerController.php:15
* @route '/create/templates/picker'
*/
PostTemplatePickerControllerForm.head = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: PostTemplatePickerController.url({
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'HEAD',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'get',
})

PostTemplatePickerController.form = PostTemplatePickerControllerForm

export default PostTemplatePickerController
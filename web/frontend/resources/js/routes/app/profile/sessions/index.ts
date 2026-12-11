import { queryParams, type RouteQueryOptions, type RouteDefinition, type RouteFormDefinition } from './../../../../wayfinder'
/**
* @see \App\Http\Controllers\App\Settings\SessionController::destroyOthers
* @see app/Http/Controllers/App/Settings/SessionController.php:14
* @route '/settings/profile/sessions'
*/
export const destroyOthers = (options?: RouteQueryOptions): RouteDefinition<'delete'> => ({
    url: destroyOthers.url(options),
    method: 'delete',
})

destroyOthers.definition = {
    methods: ["delete"],
    url: '/settings/profile/sessions',
} satisfies RouteDefinition<["delete"]>

/**
* @see \App\Http\Controllers\App\Settings\SessionController::destroyOthers
* @see app/Http/Controllers/App/Settings/SessionController.php:14
* @route '/settings/profile/sessions'
*/
destroyOthers.url = (options?: RouteQueryOptions) => {
    return destroyOthers.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\Settings\SessionController::destroyOthers
* @see app/Http/Controllers/App/Settings/SessionController.php:14
* @route '/settings/profile/sessions'
*/
destroyOthers.delete = (options?: RouteQueryOptions): RouteDefinition<'delete'> => ({
    url: destroyOthers.url(options),
    method: 'delete',
})

/**
* @see \App\Http\Controllers\App\Settings\SessionController::destroyOthers
* @see app/Http/Controllers/App/Settings/SessionController.php:14
* @route '/settings/profile/sessions'
*/
const destroyOthersForm = (options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: destroyOthers.url({
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'DELETE',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\Settings\SessionController::destroyOthers
* @see app/Http/Controllers/App/Settings/SessionController.php:14
* @route '/settings/profile/sessions'
*/
destroyOthersForm.delete = (options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: destroyOthers.url({
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'DELETE',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'post',
})

destroyOthers.form = destroyOthersForm

const sessions = {
    destroyOthers: Object.assign(destroyOthers, destroyOthers),
}

export default sessions
import { queryParams, type RouteQueryOptions, type RouteDefinition, type RouteFormDefinition } from './../../../../../wayfinder'
/**
* @see \App\Http\Controllers\App\WorkspaceCreationCheckController::store
* @see app/Http/Controllers/App/WorkspaceCreationCheckController.php:16
* @route '/workspaces/creation-check'
*/
export const store = (options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: store.url(options),
    method: 'post',
})

store.definition = {
    methods: ["post"],
    url: '/workspaces/creation-check',
} satisfies RouteDefinition<["post"]>

/**
* @see \App\Http\Controllers\App\WorkspaceCreationCheckController::store
* @see app/Http/Controllers/App/WorkspaceCreationCheckController.php:16
* @route '/workspaces/creation-check'
*/
store.url = (options?: RouteQueryOptions) => {
    return store.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\WorkspaceCreationCheckController::store
* @see app/Http/Controllers/App/WorkspaceCreationCheckController.php:16
* @route '/workspaces/creation-check'
*/
store.post = (options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: store.url(options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\WorkspaceCreationCheckController::store
* @see app/Http/Controllers/App/WorkspaceCreationCheckController.php:16
* @route '/workspaces/creation-check'
*/
const storeForm = (options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: store.url(options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\WorkspaceCreationCheckController::store
* @see app/Http/Controllers/App/WorkspaceCreationCheckController.php:16
* @route '/workspaces/creation-check'
*/
storeForm.post = (options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: store.url(options),
    method: 'post',
})

store.form = storeForm

const WorkspaceCreationCheckController = { store }

export default WorkspaceCreationCheckController
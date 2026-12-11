import { queryParams, type RouteQueryOptions, type RouteDefinition, type RouteFormDefinition } from './../../../../../../wayfinder'
/**
* @see \App\Http\Controllers\App\Settings\NotificationPreferenceController::edit
* @see app/Http/Controllers/App/Settings/NotificationPreferenceController.php:17
* @route '/settings/profile/notifications'
*/
export const edit = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: edit.url(options),
    method: 'get',
})

edit.definition = {
    methods: ["get","head"],
    url: '/settings/profile/notifications',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\App\Settings\NotificationPreferenceController::edit
* @see app/Http/Controllers/App/Settings/NotificationPreferenceController.php:17
* @route '/settings/profile/notifications'
*/
edit.url = (options?: RouteQueryOptions) => {
    return edit.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\Settings\NotificationPreferenceController::edit
* @see app/Http/Controllers/App/Settings/NotificationPreferenceController.php:17
* @route '/settings/profile/notifications'
*/
edit.get = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: edit.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\Settings\NotificationPreferenceController::edit
* @see app/Http/Controllers/App/Settings/NotificationPreferenceController.php:17
* @route '/settings/profile/notifications'
*/
edit.head = (options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: edit.url(options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\App\Settings\NotificationPreferenceController::edit
* @see app/Http/Controllers/App/Settings/NotificationPreferenceController.php:17
* @route '/settings/profile/notifications'
*/
const editForm = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: edit.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\Settings\NotificationPreferenceController::edit
* @see app/Http/Controllers/App/Settings/NotificationPreferenceController.php:17
* @route '/settings/profile/notifications'
*/
editForm.get = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: edit.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\Settings\NotificationPreferenceController::edit
* @see app/Http/Controllers/App/Settings/NotificationPreferenceController.php:17
* @route '/settings/profile/notifications'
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

/**
* @see \App\Http\Controllers\App\Settings\NotificationPreferenceController::update
* @see app/Http/Controllers/App/Settings/NotificationPreferenceController.php:35
* @route '/settings/profile/notifications'
*/
export const update = (options?: RouteQueryOptions): RouteDefinition<'patch'> => ({
    url: update.url(options),
    method: 'patch',
})

update.definition = {
    methods: ["patch"],
    url: '/settings/profile/notifications',
} satisfies RouteDefinition<["patch"]>

/**
* @see \App\Http\Controllers\App\Settings\NotificationPreferenceController::update
* @see app/Http/Controllers/App/Settings/NotificationPreferenceController.php:35
* @route '/settings/profile/notifications'
*/
update.url = (options?: RouteQueryOptions) => {
    return update.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\Settings\NotificationPreferenceController::update
* @see app/Http/Controllers/App/Settings/NotificationPreferenceController.php:35
* @route '/settings/profile/notifications'
*/
update.patch = (options?: RouteQueryOptions): RouteDefinition<'patch'> => ({
    url: update.url(options),
    method: 'patch',
})

/**
* @see \App\Http\Controllers\App\Settings\NotificationPreferenceController::update
* @see app/Http/Controllers/App/Settings/NotificationPreferenceController.php:35
* @route '/settings/profile/notifications'
*/
const updateForm = (options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: update.url({
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'PATCH',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\Settings\NotificationPreferenceController::update
* @see app/Http/Controllers/App/Settings/NotificationPreferenceController.php:35
* @route '/settings/profile/notifications'
*/
updateForm.patch = (options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: update.url({
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'PATCH',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'post',
})

update.form = updateForm

const NotificationPreferenceController = { edit, update }

export default NotificationPreferenceController
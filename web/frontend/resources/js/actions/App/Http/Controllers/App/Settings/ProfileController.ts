import { queryParams, type RouteQueryOptions, type RouteDefinition, type RouteFormDefinition } from './../../../../../../wayfinder'
/**
* @see \App\Http\Controllers\App\Settings\ProfileController::edit
* @see app/Http/Controllers/App/Settings/ProfileController.php:26
* @route '/settings/profile'
*/
export const edit = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: edit.url(options),
    method: 'get',
})

edit.definition = {
    methods: ["get","head"],
    url: '/settings/profile',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\App\Settings\ProfileController::edit
* @see app/Http/Controllers/App/Settings/ProfileController.php:26
* @route '/settings/profile'
*/
edit.url = (options?: RouteQueryOptions) => {
    return edit.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\Settings\ProfileController::edit
* @see app/Http/Controllers/App/Settings/ProfileController.php:26
* @route '/settings/profile'
*/
edit.get = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: edit.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\Settings\ProfileController::edit
* @see app/Http/Controllers/App/Settings/ProfileController.php:26
* @route '/settings/profile'
*/
edit.head = (options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: edit.url(options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\App\Settings\ProfileController::edit
* @see app/Http/Controllers/App/Settings/ProfileController.php:26
* @route '/settings/profile'
*/
const editForm = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: edit.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\Settings\ProfileController::edit
* @see app/Http/Controllers/App/Settings/ProfileController.php:26
* @route '/settings/profile'
*/
editForm.get = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: edit.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\Settings\ProfileController::edit
* @see app/Http/Controllers/App/Settings/ProfileController.php:26
* @route '/settings/profile'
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
* @see \App\Http\Controllers\App\Settings\ProfileController::update
* @see app/Http/Controllers/App/Settings/ProfileController.php:39
* @route '/settings/profile'
*/
export const update = (options?: RouteQueryOptions): RouteDefinition<'put'> => ({
    url: update.url(options),
    method: 'put',
})

update.definition = {
    methods: ["put"],
    url: '/settings/profile',
} satisfies RouteDefinition<["put"]>

/**
* @see \App\Http\Controllers\App\Settings\ProfileController::update
* @see app/Http/Controllers/App/Settings/ProfileController.php:39
* @route '/settings/profile'
*/
update.url = (options?: RouteQueryOptions) => {
    return update.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\Settings\ProfileController::update
* @see app/Http/Controllers/App/Settings/ProfileController.php:39
* @route '/settings/profile'
*/
update.put = (options?: RouteQueryOptions): RouteDefinition<'put'> => ({
    url: update.url(options),
    method: 'put',
})

/**
* @see \App\Http\Controllers\App\Settings\ProfileController::update
* @see app/Http/Controllers/App/Settings/ProfileController.php:39
* @route '/settings/profile'
*/
const updateForm = (options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: update.url({
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'PUT',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\Settings\ProfileController::update
* @see app/Http/Controllers/App/Settings/ProfileController.php:39
* @route '/settings/profile'
*/
updateForm.put = (options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: update.url({
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'PUT',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'post',
})

update.form = updateForm

/**
* @see \App\Http\Controllers\App\Settings\ProfileController::uploadPhoto
* @see app/Http/Controllers/App/Settings/ProfileController.php:55
* @route '/settings/profile/photo'
*/
export const uploadPhoto = (options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: uploadPhoto.url(options),
    method: 'post',
})

uploadPhoto.definition = {
    methods: ["post"],
    url: '/settings/profile/photo',
} satisfies RouteDefinition<["post"]>

/**
* @see \App\Http\Controllers\App\Settings\ProfileController::uploadPhoto
* @see app/Http/Controllers/App/Settings/ProfileController.php:55
* @route '/settings/profile/photo'
*/
uploadPhoto.url = (options?: RouteQueryOptions) => {
    return uploadPhoto.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\Settings\ProfileController::uploadPhoto
* @see app/Http/Controllers/App/Settings/ProfileController.php:55
* @route '/settings/profile/photo'
*/
uploadPhoto.post = (options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: uploadPhoto.url(options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\Settings\ProfileController::uploadPhoto
* @see app/Http/Controllers/App/Settings/ProfileController.php:55
* @route '/settings/profile/photo'
*/
const uploadPhotoForm = (options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: uploadPhoto.url(options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\Settings\ProfileController::uploadPhoto
* @see app/Http/Controllers/App/Settings/ProfileController.php:55
* @route '/settings/profile/photo'
*/
uploadPhotoForm.post = (options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: uploadPhoto.url(options),
    method: 'post',
})

uploadPhoto.form = uploadPhotoForm

/**
* @see \App\Http\Controllers\App\Settings\ProfileController::deletePhoto
* @see app/Http/Controllers/App/Settings/ProfileController.php:68
* @route '/settings/profile/photo'
*/
export const deletePhoto = (options?: RouteQueryOptions): RouteDefinition<'delete'> => ({
    url: deletePhoto.url(options),
    method: 'delete',
})

deletePhoto.definition = {
    methods: ["delete"],
    url: '/settings/profile/photo',
} satisfies RouteDefinition<["delete"]>

/**
* @see \App\Http\Controllers\App\Settings\ProfileController::deletePhoto
* @see app/Http/Controllers/App/Settings/ProfileController.php:68
* @route '/settings/profile/photo'
*/
deletePhoto.url = (options?: RouteQueryOptions) => {
    return deletePhoto.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\Settings\ProfileController::deletePhoto
* @see app/Http/Controllers/App/Settings/ProfileController.php:68
* @route '/settings/profile/photo'
*/
deletePhoto.delete = (options?: RouteQueryOptions): RouteDefinition<'delete'> => ({
    url: deletePhoto.url(options),
    method: 'delete',
})

/**
* @see \App\Http\Controllers\App\Settings\ProfileController::deletePhoto
* @see app/Http/Controllers/App/Settings/ProfileController.php:68
* @route '/settings/profile/photo'
*/
const deletePhotoForm = (options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: deletePhoto.url({
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'DELETE',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\Settings\ProfileController::deletePhoto
* @see app/Http/Controllers/App/Settings/ProfileController.php:68
* @route '/settings/profile/photo'
*/
deletePhotoForm.delete = (options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: deletePhoto.url({
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'DELETE',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'post',
})

deletePhoto.form = deletePhotoForm

/**
* @see \App\Http\Controllers\App\Settings\ProfileController::updateLanguage
* @see app/Http/Controllers/App/Settings/ProfileController.php:80
* @route '/settings/language'
*/
export const updateLanguage = (options?: RouteQueryOptions): RouteDefinition<'put'> => ({
    url: updateLanguage.url(options),
    method: 'put',
})

updateLanguage.definition = {
    methods: ["put"],
    url: '/settings/language',
} satisfies RouteDefinition<["put"]>

/**
* @see \App\Http\Controllers\App\Settings\ProfileController::updateLanguage
* @see app/Http/Controllers/App/Settings/ProfileController.php:80
* @route '/settings/language'
*/
updateLanguage.url = (options?: RouteQueryOptions) => {
    return updateLanguage.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\Settings\ProfileController::updateLanguage
* @see app/Http/Controllers/App/Settings/ProfileController.php:80
* @route '/settings/language'
*/
updateLanguage.put = (options?: RouteQueryOptions): RouteDefinition<'put'> => ({
    url: updateLanguage.url(options),
    method: 'put',
})

/**
* @see \App\Http\Controllers\App\Settings\ProfileController::updateLanguage
* @see app/Http/Controllers/App/Settings/ProfileController.php:80
* @route '/settings/language'
*/
const updateLanguageForm = (options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: updateLanguage.url({
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'PUT',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\Settings\ProfileController::updateLanguage
* @see app/Http/Controllers/App/Settings/ProfileController.php:80
* @route '/settings/language'
*/
updateLanguageForm.put = (options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: updateLanguage.url({
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'PUT',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'post',
})

updateLanguage.form = updateLanguageForm

/**
* @see \App\Http\Controllers\App\Settings\ProfileController::destroy
* @see app/Http/Controllers/App/Settings/ProfileController.php:91
* @route '/settings/profile'
*/
export const destroy = (options?: RouteQueryOptions): RouteDefinition<'delete'> => ({
    url: destroy.url(options),
    method: 'delete',
})

destroy.definition = {
    methods: ["delete"],
    url: '/settings/profile',
} satisfies RouteDefinition<["delete"]>

/**
* @see \App\Http\Controllers\App\Settings\ProfileController::destroy
* @see app/Http/Controllers/App/Settings/ProfileController.php:91
* @route '/settings/profile'
*/
destroy.url = (options?: RouteQueryOptions) => {
    return destroy.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\Settings\ProfileController::destroy
* @see app/Http/Controllers/App/Settings/ProfileController.php:91
* @route '/settings/profile'
*/
destroy.delete = (options?: RouteQueryOptions): RouteDefinition<'delete'> => ({
    url: destroy.url(options),
    method: 'delete',
})

/**
* @see \App\Http\Controllers\App\Settings\ProfileController::destroy
* @see app/Http/Controllers/App/Settings/ProfileController.php:91
* @route '/settings/profile'
*/
const destroyForm = (options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: destroy.url({
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'DELETE',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\Settings\ProfileController::destroy
* @see app/Http/Controllers/App/Settings/ProfileController.php:91
* @route '/settings/profile'
*/
destroyForm.delete = (options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: destroy.url({
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'DELETE',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'post',
})

destroy.form = destroyForm

const ProfileController = { edit, update, uploadPhoto, deletePhoto, updateLanguage, destroy }

export default ProfileController
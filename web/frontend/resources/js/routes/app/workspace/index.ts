import { queryParams, type RouteQueryOptions, type RouteDefinition, type RouteFormDefinition } from './../../../wayfinder'
import settings69f00b from './settings'
/**
* @see \App\Http\Controllers\App\WorkspaceController::settings
* @see app/Http/Controllers/App/WorkspaceController.php:134
* @route '/settings/workspace'
*/
export const settings = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: settings.url(options),
    method: 'get',
})

settings.definition = {
    methods: ["get","head"],
    url: '/settings/workspace',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\App\WorkspaceController::settings
* @see app/Http/Controllers/App/WorkspaceController.php:134
* @route '/settings/workspace'
*/
settings.url = (options?: RouteQueryOptions) => {
    return settings.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\WorkspaceController::settings
* @see app/Http/Controllers/App/WorkspaceController.php:134
* @route '/settings/workspace'
*/
settings.get = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: settings.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\WorkspaceController::settings
* @see app/Http/Controllers/App/WorkspaceController.php:134
* @route '/settings/workspace'
*/
settings.head = (options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: settings.url(options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\App\WorkspaceController::settings
* @see app/Http/Controllers/App/WorkspaceController.php:134
* @route '/settings/workspace'
*/
const settingsForm = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: settings.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\WorkspaceController::settings
* @see app/Http/Controllers/App/WorkspaceController.php:134
* @route '/settings/workspace'
*/
settingsForm.get = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: settings.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\WorkspaceController::settings
* @see app/Http/Controllers/App/WorkspaceController.php:134
* @route '/settings/workspace'
*/
settingsForm.head = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: settings.url({
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'HEAD',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'get',
})

settings.form = settingsForm

/**
* @see \App\Http\Controllers\App\WorkspaceController::uploadLogo
* @see app/Http/Controllers/App/WorkspaceController.php:157
* @route '/settings/workspace/logo'
*/
export const uploadLogo = (options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: uploadLogo.url(options),
    method: 'post',
})

uploadLogo.definition = {
    methods: ["post"],
    url: '/settings/workspace/logo',
} satisfies RouteDefinition<["post"]>

/**
* @see \App\Http\Controllers\App\WorkspaceController::uploadLogo
* @see app/Http/Controllers/App/WorkspaceController.php:157
* @route '/settings/workspace/logo'
*/
uploadLogo.url = (options?: RouteQueryOptions) => {
    return uploadLogo.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\WorkspaceController::uploadLogo
* @see app/Http/Controllers/App/WorkspaceController.php:157
* @route '/settings/workspace/logo'
*/
uploadLogo.post = (options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: uploadLogo.url(options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\WorkspaceController::uploadLogo
* @see app/Http/Controllers/App/WorkspaceController.php:157
* @route '/settings/workspace/logo'
*/
const uploadLogoForm = (options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: uploadLogo.url(options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\WorkspaceController::uploadLogo
* @see app/Http/Controllers/App/WorkspaceController.php:157
* @route '/settings/workspace/logo'
*/
uploadLogoForm.post = (options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: uploadLogo.url(options),
    method: 'post',
})

uploadLogo.form = uploadLogoForm

/**
* @see \App\Http\Controllers\App\WorkspaceController::deleteLogo
* @see app/Http/Controllers/App/WorkspaceController.php:174
* @route '/settings/workspace/logo'
*/
export const deleteLogo = (options?: RouteQueryOptions): RouteDefinition<'delete'> => ({
    url: deleteLogo.url(options),
    method: 'delete',
})

deleteLogo.definition = {
    methods: ["delete"],
    url: '/settings/workspace/logo',
} satisfies RouteDefinition<["delete"]>

/**
* @see \App\Http\Controllers\App\WorkspaceController::deleteLogo
* @see app/Http/Controllers/App/WorkspaceController.php:174
* @route '/settings/workspace/logo'
*/
deleteLogo.url = (options?: RouteQueryOptions) => {
    return deleteLogo.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\WorkspaceController::deleteLogo
* @see app/Http/Controllers/App/WorkspaceController.php:174
* @route '/settings/workspace/logo'
*/
deleteLogo.delete = (options?: RouteQueryOptions): RouteDefinition<'delete'> => ({
    url: deleteLogo.url(options),
    method: 'delete',
})

/**
* @see \App\Http\Controllers\App\WorkspaceController::deleteLogo
* @see app/Http/Controllers/App/WorkspaceController.php:174
* @route '/settings/workspace/logo'
*/
const deleteLogoForm = (options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: deleteLogo.url({
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'DELETE',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\WorkspaceController::deleteLogo
* @see app/Http/Controllers/App/WorkspaceController.php:174
* @route '/settings/workspace/logo'
*/
deleteLogoForm.delete = (options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: deleteLogo.url({
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'DELETE',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'post',
})

deleteLogo.form = deleteLogoForm

/**
* @see \App\Http\Controllers\App\ChannelController::channels
* @see app/Http/Controllers/App/ChannelController.php:50
* @route '/settings/workspace/channels'
*/
export const channels = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: channels.url(options),
    method: 'get',
})

channels.definition = {
    methods: ["get","head"],
    url: '/settings/workspace/channels',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\App\ChannelController::channels
* @see app/Http/Controllers/App/ChannelController.php:50
* @route '/settings/workspace/channels'
*/
channels.url = (options?: RouteQueryOptions) => {
    return channels.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\ChannelController::channels
* @see app/Http/Controllers/App/ChannelController.php:50
* @route '/settings/workspace/channels'
*/
channels.get = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: channels.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\ChannelController::channels
* @see app/Http/Controllers/App/ChannelController.php:50
* @route '/settings/workspace/channels'
*/
channels.head = (options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: channels.url(options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\App\ChannelController::channels
* @see app/Http/Controllers/App/ChannelController.php:50
* @route '/settings/workspace/channels'
*/
const channelsForm = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: channels.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\ChannelController::channels
* @see app/Http/Controllers/App/ChannelController.php:50
* @route '/settings/workspace/channels'
*/
channelsForm.get = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: channels.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\ChannelController::channels
* @see app/Http/Controllers/App/ChannelController.php:50
* @route '/settings/workspace/channels'
*/
channelsForm.head = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: channels.url({
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'HEAD',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'get',
})

channels.form = channelsForm

const workspace = {
    settings: Object.assign(settings, settings69f00b),
    uploadLogo: Object.assign(uploadLogo, uploadLogo),
    deleteLogo: Object.assign(deleteLogo, deleteLogo),
    channels: Object.assign(channels, channels),
}

export default workspace
import { queryParams, type RouteQueryOptions, type RouteDefinition, type RouteFormDefinition } from './../../wayfinder'
import uploads from './uploads'
import analytics from './analytics'
import posts from './posts'
import workspace from './workspace'
import signatures from './signatures'
import ideas from './ideas'
import ideaStages from './idea-stages'
import labels from './labels'
import socialAccounts from './social-accounts'
import channels from './channels'
import repurposeSourceFormats from './repurpose-source-formats'
import repurposes from './repurposes'
import webhooks from './webhooks'
import apiKeys from './api-keys'
/**
* @see \App\Http\Controllers\Api\PlatformController::contentTypes
* @see app/Http/Controllers/Api/PlatformController.php:18
* @route '/api/content-types'
*/
export const contentTypes = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: contentTypes.url(options),
    method: 'get',
})

contentTypes.definition = {
    methods: ["get","head"],
    url: '/api/content-types',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\Api\PlatformController::contentTypes
* @see app/Http/Controllers/Api/PlatformController.php:18
* @route '/api/content-types'
*/
contentTypes.url = (options?: RouteQueryOptions) => {
    return contentTypes.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\Api\PlatformController::contentTypes
* @see app/Http/Controllers/Api/PlatformController.php:18
* @route '/api/content-types'
*/
contentTypes.get = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: contentTypes.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Api\PlatformController::contentTypes
* @see app/Http/Controllers/Api/PlatformController.php:18
* @route '/api/content-types'
*/
contentTypes.head = (options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: contentTypes.url(options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\Api\PlatformController::contentTypes
* @see app/Http/Controllers/Api/PlatformController.php:18
* @route '/api/content-types'
*/
const contentTypesForm = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: contentTypes.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Api\PlatformController::contentTypes
* @see app/Http/Controllers/Api/PlatformController.php:18
* @route '/api/content-types'
*/
contentTypesForm.get = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: contentTypes.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Api\PlatformController::contentTypes
* @see app/Http/Controllers/Api/PlatformController.php:18
* @route '/api/content-types'
*/
contentTypesForm.head = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: contentTypes.url({
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'HEAD',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'get',
})

contentTypes.form = contentTypesForm

const api = {
    uploads: Object.assign(uploads, uploads),
    analytics: Object.assign(analytics, analytics),
    posts: Object.assign(posts, posts),
    contentTypes: Object.assign(contentTypes, contentTypes),
    workspace: Object.assign(workspace, workspace),
    signatures: Object.assign(signatures, signatures),
    ideas: Object.assign(ideas, ideas),
    ideaStages: Object.assign(ideaStages, ideaStages),
    labels: Object.assign(labels, labels),
    socialAccounts: Object.assign(socialAccounts, socialAccounts),
    channels: Object.assign(channels, channels),
    repurposeSourceFormats: Object.assign(repurposeSourceFormats, repurposeSourceFormats),
    repurposes: Object.assign(repurposes, repurposes),
    webhooks: Object.assign(webhooks, webhooks),
    apiKeys: Object.assign(apiKeys, apiKeys),
}

export default api
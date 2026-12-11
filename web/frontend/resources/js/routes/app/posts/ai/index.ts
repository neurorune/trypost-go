import { queryParams, type RouteQueryOptions, type RouteDefinition, type RouteFormDefinition } from './../../../../wayfinder'
/**
* @see \App\Http\Controllers\App\PostAiAssistantController::__invoke
* @see app/Http/Controllers/App/PostAiAssistantController.php:24
* @route '/posts/ai/assist'
*/
export const assist = (options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: assist.url(options),
    method: 'post',
})

assist.definition = {
    methods: ["post"],
    url: '/posts/ai/assist',
} satisfies RouteDefinition<["post"]>

/**
* @see \App\Http\Controllers\App\PostAiAssistantController::__invoke
* @see app/Http/Controllers/App/PostAiAssistantController.php:24
* @route '/posts/ai/assist'
*/
assist.url = (options?: RouteQueryOptions) => {
    return assist.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\PostAiAssistantController::__invoke
* @see app/Http/Controllers/App/PostAiAssistantController.php:24
* @route '/posts/ai/assist'
*/
assist.post = (options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: assist.url(options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\PostAiAssistantController::__invoke
* @see app/Http/Controllers/App/PostAiAssistantController.php:24
* @route '/posts/ai/assist'
*/
const assistForm = (options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: assist.url(options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\PostAiAssistantController::__invoke
* @see app/Http/Controllers/App/PostAiAssistantController.php:24
* @route '/posts/ai/assist'
*/
assistForm.post = (options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: assist.url(options),
    method: 'post',
})

assist.form = assistForm

/**
* @see \App\Http\Controllers\App\MediaAltTextController::__invoke
* @see app/Http/Controllers/App/MediaAltTextController.php:19
* @route '/posts/ai/alt-text'
*/
export const altText = (options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: altText.url(options),
    method: 'post',
})

altText.definition = {
    methods: ["post"],
    url: '/posts/ai/alt-text',
} satisfies RouteDefinition<["post"]>

/**
* @see \App\Http\Controllers\App\MediaAltTextController::__invoke
* @see app/Http/Controllers/App/MediaAltTextController.php:19
* @route '/posts/ai/alt-text'
*/
altText.url = (options?: RouteQueryOptions) => {
    return altText.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\MediaAltTextController::__invoke
* @see app/Http/Controllers/App/MediaAltTextController.php:19
* @route '/posts/ai/alt-text'
*/
altText.post = (options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: altText.url(options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\MediaAltTextController::__invoke
* @see app/Http/Controllers/App/MediaAltTextController.php:19
* @route '/posts/ai/alt-text'
*/
const altTextForm = (options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: altText.url(options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\MediaAltTextController::__invoke
* @see app/Http/Controllers/App/MediaAltTextController.php:19
* @route '/posts/ai/alt-text'
*/
altTextForm.post = (options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: altText.url(options),
    method: 'post',
})

altText.form = altTextForm

const ai = {
    assist: Object.assign(assist, assist),
    altText: Object.assign(altText, altText),
}

export default ai
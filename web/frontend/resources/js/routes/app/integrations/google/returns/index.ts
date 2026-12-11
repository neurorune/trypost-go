import { queryParams, type RouteQueryOptions, type RouteDefinition, type RouteFormDefinition, applyUrlDefaults } from './../../../../../wayfinder'
/**
* @see \App\Http\Controllers\App\GoogleMediaController::claim
* @see app/Http/Controllers/App/GoogleMediaController.php:155
* @route '/integrations/google/returns/{nonce}'
*/
export const claim = (args: { nonce: string | number } | [nonce: string | number ] | string | number, options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: claim.url(args, options),
    method: 'post',
})

claim.definition = {
    methods: ["post"],
    url: '/integrations/google/returns/{nonce}',
} satisfies RouteDefinition<["post"]>

/**
* @see \App\Http\Controllers\App\GoogleMediaController::claim
* @see app/Http/Controllers/App/GoogleMediaController.php:155
* @route '/integrations/google/returns/{nonce}'
*/
claim.url = (args: { nonce: string | number } | [nonce: string | number ] | string | number, options?: RouteQueryOptions) => {
    if (typeof args === 'string' || typeof args === 'number') {
        args = { nonce: args }
    }

    if (Array.isArray(args)) {
        args = {
            nonce: args[0],
        }
    }

    args = applyUrlDefaults(args)

    const parsedArgs = {
        nonce: args.nonce,
    }

    return claim.definition.url
            .replace('{nonce}', parsedArgs.nonce.toString())
            .replace(/\/+$/, '') + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\GoogleMediaController::claim
* @see app/Http/Controllers/App/GoogleMediaController.php:155
* @route '/integrations/google/returns/{nonce}'
*/
claim.post = (args: { nonce: string | number } | [nonce: string | number ] | string | number, options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: claim.url(args, options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\GoogleMediaController::claim
* @see app/Http/Controllers/App/GoogleMediaController.php:155
* @route '/integrations/google/returns/{nonce}'
*/
const claimForm = (args: { nonce: string | number } | [nonce: string | number ] | string | number, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: claim.url(args, options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\GoogleMediaController::claim
* @see app/Http/Controllers/App/GoogleMediaController.php:155
* @route '/integrations/google/returns/{nonce}'
*/
claimForm.post = (args: { nonce: string | number } | [nonce: string | number ] | string | number, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: claim.url(args, options),
    method: 'post',
})

claim.form = claimForm

const returns = {
    claim: Object.assign(claim, claim),
}

export default returns
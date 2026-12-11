import { queryParams, type RouteQueryOptions, type RouteDefinition, type RouteFormDefinition } from './../../wayfinder'
import oauth from './oauth'
/**
* @see vendor/laravel/mcp/src/Server/Registrar.php:49
* @route '/mcp/trypost'
*/
export const trypost = (options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: trypost.url(options),
    method: 'post',
})

trypost.definition = {
    methods: ["post"],
    url: '/mcp/trypost',
} satisfies RouteDefinition<["post"]>

/**
* @see vendor/laravel/mcp/src/Server/Registrar.php:49
* @route '/mcp/trypost'
*/
trypost.url = (options?: RouteQueryOptions) => {
    return trypost.definition.url + queryParams(options)
}

/**
* @see vendor/laravel/mcp/src/Server/Registrar.php:49
* @route '/mcp/trypost'
*/
trypost.post = (options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: trypost.url(options),
    method: 'post',
})

/**
* @see vendor/laravel/mcp/src/Server/Registrar.php:49
* @route '/mcp/trypost'
*/
const trypostForm = (options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: trypost.url(options),
    method: 'post',
})

/**
* @see vendor/laravel/mcp/src/Server/Registrar.php:49
* @route '/mcp/trypost'
*/
trypostForm.post = (options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: trypost.url(options),
    method: 'post',
})

trypost.form = trypostForm

const mcp = {
    oauth: Object.assign(oauth, oauth),
    trypost: Object.assign(trypost, trypost),
}

export default mcp
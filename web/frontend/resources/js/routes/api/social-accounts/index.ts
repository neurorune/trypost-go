import { queryParams, type RouteQueryOptions, type RouteDefinition, type RouteFormDefinition, applyUrlDefaults } from './../../../wayfinder'
import boards37ad63 from './boards'
import instagramAudioEf2c4d from './instagram-audio'
/**
* @see \App\Http\Controllers\Api\SocialAccountController::index
* @see app/Http/Controllers/Api/SocialAccountController.php:13
* @route '/api/social-accounts'
*/
export const index = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: index.url(options),
    method: 'get',
})

index.definition = {
    methods: ["get","head"],
    url: '/api/social-accounts',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\Api\SocialAccountController::index
* @see app/Http/Controllers/Api/SocialAccountController.php:13
* @route '/api/social-accounts'
*/
index.url = (options?: RouteQueryOptions) => {
    return index.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\Api\SocialAccountController::index
* @see app/Http/Controllers/Api/SocialAccountController.php:13
* @route '/api/social-accounts'
*/
index.get = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: index.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Api\SocialAccountController::index
* @see app/Http/Controllers/Api/SocialAccountController.php:13
* @route '/api/social-accounts'
*/
index.head = (options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: index.url(options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\Api\SocialAccountController::index
* @see app/Http/Controllers/Api/SocialAccountController.php:13
* @route '/api/social-accounts'
*/
const indexForm = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: index.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Api\SocialAccountController::index
* @see app/Http/Controllers/Api/SocialAccountController.php:13
* @route '/api/social-accounts'
*/
indexForm.get = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: index.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Api\SocialAccountController::index
* @see app/Http/Controllers/Api/SocialAccountController.php:13
* @route '/api/social-accounts'
*/
indexForm.head = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: index.url({
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'HEAD',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'get',
})

index.form = indexForm

/**
* @see \App\Http\Controllers\Api\PinterestBoardController::boards
* @see app/Http/Controllers/Api/PinterestBoardController.php:25
* @route '/api/social-accounts/{account}/boards'
*/
export const boards = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: boards.url(args, options),
    method: 'get',
})

boards.definition = {
    methods: ["get","head"],
    url: '/api/social-accounts/{account}/boards',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\Api\PinterestBoardController::boards
* @see app/Http/Controllers/Api/PinterestBoardController.php:25
* @route '/api/social-accounts/{account}/boards'
*/
boards.url = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions) => {
    if (typeof args === 'string' || typeof args === 'number') {
        args = { account: args }
    }

    if (typeof args === 'object' && !Array.isArray(args) && 'id' in args) {
        args = { account: args.id }
    }

    if (Array.isArray(args)) {
        args = {
            account: args[0],
        }
    }

    args = applyUrlDefaults(args)

    const parsedArgs = {
        account: typeof args.account === 'object'
        ? args.account.id
        : args.account,
    }

    return boards.definition.url
            .replace('{account}', parsedArgs.account.toString())
            .replace(/\/+$/, '') + queryParams(options)
}

/**
* @see \App\Http\Controllers\Api\PinterestBoardController::boards
* @see app/Http/Controllers/Api/PinterestBoardController.php:25
* @route '/api/social-accounts/{account}/boards'
*/
boards.get = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: boards.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Api\PinterestBoardController::boards
* @see app/Http/Controllers/Api/PinterestBoardController.php:25
* @route '/api/social-accounts/{account}/boards'
*/
boards.head = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: boards.url(args, options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\Api\PinterestBoardController::boards
* @see app/Http/Controllers/Api/PinterestBoardController.php:25
* @route '/api/social-accounts/{account}/boards'
*/
const boardsForm = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: boards.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Api\PinterestBoardController::boards
* @see app/Http/Controllers/Api/PinterestBoardController.php:25
* @route '/api/social-accounts/{account}/boards'
*/
boardsForm.get = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: boards.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Api\PinterestBoardController::boards
* @see app/Http/Controllers/Api/PinterestBoardController.php:25
* @route '/api/social-accounts/{account}/boards'
*/
boardsForm.head = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: boards.url(args, {
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'HEAD',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'get',
})

boards.form = boardsForm

/**
* @see \App\Http\Controllers\Api\TikTokCreatorInfoController::tiktokCreatorInfo
* @see app/Http/Controllers/Api/TikTokCreatorInfoController.php:17
* @route '/api/social-accounts/{account}/tiktok-creator-info'
*/
export const tiktokCreatorInfo = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: tiktokCreatorInfo.url(args, options),
    method: 'get',
})

tiktokCreatorInfo.definition = {
    methods: ["get","head"],
    url: '/api/social-accounts/{account}/tiktok-creator-info',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\Api\TikTokCreatorInfoController::tiktokCreatorInfo
* @see app/Http/Controllers/Api/TikTokCreatorInfoController.php:17
* @route '/api/social-accounts/{account}/tiktok-creator-info'
*/
tiktokCreatorInfo.url = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions) => {
    if (typeof args === 'string' || typeof args === 'number') {
        args = { account: args }
    }

    if (typeof args === 'object' && !Array.isArray(args) && 'id' in args) {
        args = { account: args.id }
    }

    if (Array.isArray(args)) {
        args = {
            account: args[0],
        }
    }

    args = applyUrlDefaults(args)

    const parsedArgs = {
        account: typeof args.account === 'object'
        ? args.account.id
        : args.account,
    }

    return tiktokCreatorInfo.definition.url
            .replace('{account}', parsedArgs.account.toString())
            .replace(/\/+$/, '') + queryParams(options)
}

/**
* @see \App\Http\Controllers\Api\TikTokCreatorInfoController::tiktokCreatorInfo
* @see app/Http/Controllers/Api/TikTokCreatorInfoController.php:17
* @route '/api/social-accounts/{account}/tiktok-creator-info'
*/
tiktokCreatorInfo.get = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: tiktokCreatorInfo.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Api\TikTokCreatorInfoController::tiktokCreatorInfo
* @see app/Http/Controllers/Api/TikTokCreatorInfoController.php:17
* @route '/api/social-accounts/{account}/tiktok-creator-info'
*/
tiktokCreatorInfo.head = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: tiktokCreatorInfo.url(args, options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\Api\TikTokCreatorInfoController::tiktokCreatorInfo
* @see app/Http/Controllers/Api/TikTokCreatorInfoController.php:17
* @route '/api/social-accounts/{account}/tiktok-creator-info'
*/
const tiktokCreatorInfoForm = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: tiktokCreatorInfo.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Api\TikTokCreatorInfoController::tiktokCreatorInfo
* @see app/Http/Controllers/Api/TikTokCreatorInfoController.php:17
* @route '/api/social-accounts/{account}/tiktok-creator-info'
*/
tiktokCreatorInfoForm.get = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: tiktokCreatorInfo.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Api\TikTokCreatorInfoController::tiktokCreatorInfo
* @see app/Http/Controllers/Api/TikTokCreatorInfoController.php:17
* @route '/api/social-accounts/{account}/tiktok-creator-info'
*/
tiktokCreatorInfoForm.head = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: tiktokCreatorInfo.url(args, {
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'HEAD',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'get',
})

tiktokCreatorInfo.form = tiktokCreatorInfoForm

/**
* @see \App\Http\Controllers\Api\InstagramAudioController::instagramAudio
* @see app/Http/Controllers/Api/InstagramAudioController.php:22
* @route '/api/social-accounts/{account}/instagram-audio'
*/
export const instagramAudio = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: instagramAudio.url(args, options),
    method: 'get',
})

instagramAudio.definition = {
    methods: ["get","head"],
    url: '/api/social-accounts/{account}/instagram-audio',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\Api\InstagramAudioController::instagramAudio
* @see app/Http/Controllers/Api/InstagramAudioController.php:22
* @route '/api/social-accounts/{account}/instagram-audio'
*/
instagramAudio.url = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions) => {
    if (typeof args === 'string' || typeof args === 'number') {
        args = { account: args }
    }

    if (typeof args === 'object' && !Array.isArray(args) && 'id' in args) {
        args = { account: args.id }
    }

    if (Array.isArray(args)) {
        args = {
            account: args[0],
        }
    }

    args = applyUrlDefaults(args)

    const parsedArgs = {
        account: typeof args.account === 'object'
        ? args.account.id
        : args.account,
    }

    return instagramAudio.definition.url
            .replace('{account}', parsedArgs.account.toString())
            .replace(/\/+$/, '') + queryParams(options)
}

/**
* @see \App\Http\Controllers\Api\InstagramAudioController::instagramAudio
* @see app/Http/Controllers/Api/InstagramAudioController.php:22
* @route '/api/social-accounts/{account}/instagram-audio'
*/
instagramAudio.get = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: instagramAudio.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Api\InstagramAudioController::instagramAudio
* @see app/Http/Controllers/Api/InstagramAudioController.php:22
* @route '/api/social-accounts/{account}/instagram-audio'
*/
instagramAudio.head = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: instagramAudio.url(args, options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\Api\InstagramAudioController::instagramAudio
* @see app/Http/Controllers/Api/InstagramAudioController.php:22
* @route '/api/social-accounts/{account}/instagram-audio'
*/
const instagramAudioForm = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: instagramAudio.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Api\InstagramAudioController::instagramAudio
* @see app/Http/Controllers/Api/InstagramAudioController.php:22
* @route '/api/social-accounts/{account}/instagram-audio'
*/
instagramAudioForm.get = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: instagramAudio.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Api\InstagramAudioController::instagramAudio
* @see app/Http/Controllers/Api/InstagramAudioController.php:22
* @route '/api/social-accounts/{account}/instagram-audio'
*/
instagramAudioForm.head = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: instagramAudio.url(args, {
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'HEAD',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'get',
})

instagramAudio.form = instagramAudioForm

/**
* @see \App\Http\Controllers\Api\DiscordController::channels
* @see app/Http/Controllers/Api/DiscordController.php:17
* @route '/api/social-accounts/{account}/channels'
*/
export const channels = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: channels.url(args, options),
    method: 'get',
})

channels.definition = {
    methods: ["get","head"],
    url: '/api/social-accounts/{account}/channels',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\Api\DiscordController::channels
* @see app/Http/Controllers/Api/DiscordController.php:17
* @route '/api/social-accounts/{account}/channels'
*/
channels.url = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions) => {
    if (typeof args === 'string' || typeof args === 'number') {
        args = { account: args }
    }

    if (typeof args === 'object' && !Array.isArray(args) && 'id' in args) {
        args = { account: args.id }
    }

    if (Array.isArray(args)) {
        args = {
            account: args[0],
        }
    }

    args = applyUrlDefaults(args)

    const parsedArgs = {
        account: typeof args.account === 'object'
        ? args.account.id
        : args.account,
    }

    return channels.definition.url
            .replace('{account}', parsedArgs.account.toString())
            .replace(/\/+$/, '') + queryParams(options)
}

/**
* @see \App\Http\Controllers\Api\DiscordController::channels
* @see app/Http/Controllers/Api/DiscordController.php:17
* @route '/api/social-accounts/{account}/channels'
*/
channels.get = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: channels.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Api\DiscordController::channels
* @see app/Http/Controllers/Api/DiscordController.php:17
* @route '/api/social-accounts/{account}/channels'
*/
channels.head = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: channels.url(args, options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\Api\DiscordController::channels
* @see app/Http/Controllers/Api/DiscordController.php:17
* @route '/api/social-accounts/{account}/channels'
*/
const channelsForm = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: channels.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Api\DiscordController::channels
* @see app/Http/Controllers/Api/DiscordController.php:17
* @route '/api/social-accounts/{account}/channels'
*/
channelsForm.get = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: channels.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Api\DiscordController::channels
* @see app/Http/Controllers/Api/DiscordController.php:17
* @route '/api/social-accounts/{account}/channels'
*/
channelsForm.head = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: channels.url(args, {
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'HEAD',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'get',
})

channels.form = channelsForm

const socialAccounts = {
    index: Object.assign(index, index),
    boards: Object.assign(boards, boards37ad63),
    tiktokCreatorInfo: Object.assign(tiktokCreatorInfo, tiktokCreatorInfo),
    instagramAudio: Object.assign(instagramAudio, instagramAudioEf2c4d),
    channels: Object.assign(channels, channels),
}

export default socialAccounts
import BillingController from './BillingController'
import WelcomeController from './WelcomeController'
import ReferralSourceController from './ReferralSourceController'
import ChangelogEntryViewController from './ChangelogEntryViewController'
import ChangelogEntryReactionController from './ChangelogEntryReactionController'
import WorkspaceController from './WorkspaceController'
import WorkspaceCreationCheckController from './WorkspaceCreationCheckController'
import ChannelPostingScheduleController from './ChannelPostingScheduleController'
import DiscordController from './DiscordController'
import InstagramAudioController from './InstagramAudioController'
import PinterestBoardController from './PinterestBoardController'
import ChannelController from './ChannelController'
import ChannelQueueController from './ChannelQueueController'
import InsightsController from './InsightsController'
import PostController from './PostController'
import ComposerLiveDataController from './ComposerLiveDataController'
import ComposerAccountDataController from './ComposerAccountDataController'
import PostScheduleController from './PostScheduleController'
import PostApprovalController from './PostApprovalController'
import PostLabelController from './PostLabelController'
import PostRecurrenceController from './PostRecurrenceController'
import PostGroupController from './PostGroupController'
import LinkPreviewController from './LinkPreviewController'
import LinkPreviewMediaController from './LinkPreviewMediaController'
import PostAiAssistantController from './PostAiAssistantController'
import MediaAltTextController from './MediaAltTextController'
import PostNoteMentionableController from './PostNoteMentionableController'
import PostNoteController from './PostNoteController'
import PostNoteReactionController from './PostNoteReactionController'
import WorkspaceInviteController from './WorkspaceInviteController'
import WorkspaceSignatureController from './WorkspaceSignatureController'
import MediaUploadController from './MediaUploadController'
import MediaFileController from './MediaFileController'
import GiphyController from './GiphyController'
import UnsplashController from './UnsplashController'
import MediaImportController from './MediaImportController'
import GooglePhotosSessionController from './GooglePhotosSessionController'
import GoogleMediaController from './GoogleMediaController'
import CanvaController from './CanvaController'
import IdeaStageController from './IdeaStageController'
import IdeaController from './IdeaController'
import IdeaGenerateController from './IdeaGenerateController'
import RssFeedController from './RssFeedController'
import RssFeedCollectionController from './RssFeedCollectionController'
import RssFeedItemController from './RssFeedItemController'
import PostTemplateController from './PostTemplateController'
import PostTemplatePickerController from './PostTemplatePickerController'
import LibraryTemplateController from './LibraryTemplateController'
import WorkspaceLabelController from './WorkspaceLabelController'
import ApiKeyController from './ApiKeyController'
import McpSettingsController from './McpSettingsController'
import McpPromptController from './McpPromptController'
import TourController from './TourController'
import RepurposeController from './RepurposeController'
import WebhookController from './WebhookController'
import Settings from './Settings'

const App = {
    BillingController: Object.assign(BillingController, BillingController),
    WelcomeController: Object.assign(WelcomeController, WelcomeController),
    ReferralSourceController: Object.assign(ReferralSourceController, ReferralSourceController),
    ChangelogEntryViewController: Object.assign(ChangelogEntryViewController, ChangelogEntryViewController),
    ChangelogEntryReactionController: Object.assign(ChangelogEntryReactionController, ChangelogEntryReactionController),
    WorkspaceController: Object.assign(WorkspaceController, WorkspaceController),
    WorkspaceCreationCheckController: Object.assign(WorkspaceCreationCheckController, WorkspaceCreationCheckController),
    ChannelPostingScheduleController: Object.assign(ChannelPostingScheduleController, ChannelPostingScheduleController),
    DiscordController: Object.assign(DiscordController, DiscordController),
    InstagramAudioController: Object.assign(InstagramAudioController, InstagramAudioController),
    PinterestBoardController: Object.assign(PinterestBoardController, PinterestBoardController),
    ChannelController: Object.assign(ChannelController, ChannelController),
    ChannelQueueController: Object.assign(ChannelQueueController, ChannelQueueController),
    InsightsController: Object.assign(InsightsController, InsightsController),
    PostController: Object.assign(PostController, PostController),
    ComposerLiveDataController: Object.assign(ComposerLiveDataController, ComposerLiveDataController),
    ComposerAccountDataController: Object.assign(ComposerAccountDataController, ComposerAccountDataController),
    PostScheduleController: Object.assign(PostScheduleController, PostScheduleController),
    PostApprovalController: Object.assign(PostApprovalController, PostApprovalController),
    PostLabelController: Object.assign(PostLabelController, PostLabelController),
    PostRecurrenceController: Object.assign(PostRecurrenceController, PostRecurrenceController),
    PostGroupController: Object.assign(PostGroupController, PostGroupController),
    LinkPreviewController: Object.assign(LinkPreviewController, LinkPreviewController),
    LinkPreviewMediaController: Object.assign(LinkPreviewMediaController, LinkPreviewMediaController),
    PostAiAssistantController: Object.assign(PostAiAssistantController, PostAiAssistantController),
    MediaAltTextController: Object.assign(MediaAltTextController, MediaAltTextController),
    PostNoteMentionableController: Object.assign(PostNoteMentionableController, PostNoteMentionableController),
    PostNoteController: Object.assign(PostNoteController, PostNoteController),
    PostNoteReactionController: Object.assign(PostNoteReactionController, PostNoteReactionController),
    WorkspaceInviteController: Object.assign(WorkspaceInviteController, WorkspaceInviteController),
    WorkspaceSignatureController: Object.assign(WorkspaceSignatureController, WorkspaceSignatureController),
    MediaUploadController: Object.assign(MediaUploadController, MediaUploadController),
    MediaFileController: Object.assign(MediaFileController, MediaFileController),
    GiphyController: Object.assign(GiphyController, GiphyController),
    UnsplashController: Object.assign(UnsplashController, UnsplashController),
    MediaImportController: Object.assign(MediaImportController, MediaImportController),
    GooglePhotosSessionController: Object.assign(GooglePhotosSessionController, GooglePhotosSessionController),
    GoogleMediaController: Object.assign(GoogleMediaController, GoogleMediaController),
    CanvaController: Object.assign(CanvaController, CanvaController),
    IdeaStageController: Object.assign(IdeaStageController, IdeaStageController),
    IdeaController: Object.assign(IdeaController, IdeaController),
    IdeaGenerateController: Object.assign(IdeaGenerateController, IdeaGenerateController),
    RssFeedController: Object.assign(RssFeedController, RssFeedController),
    RssFeedCollectionController: Object.assign(RssFeedCollectionController, RssFeedCollectionController),
    RssFeedItemController: Object.assign(RssFeedItemController, RssFeedItemController),
    PostTemplateController: Object.assign(PostTemplateController, PostTemplateController),
    PostTemplatePickerController: Object.assign(PostTemplatePickerController, PostTemplatePickerController),
    LibraryTemplateController: Object.assign(LibraryTemplateController, LibraryTemplateController),
    WorkspaceLabelController: Object.assign(WorkspaceLabelController, WorkspaceLabelController),
    ApiKeyController: Object.assign(ApiKeyController, ApiKeyController),
    McpSettingsController: Object.assign(McpSettingsController, McpSettingsController),
    McpPromptController: Object.assign(McpPromptController, McpPromptController),
    TourController: Object.assign(TourController, TourController),
    RepurposeController: Object.assign(RepurposeController, RepurposeController),
    WebhookController: Object.assign(WebhookController, WebhookController),
    Settings: Object.assign(Settings, Settings),
}

export default App
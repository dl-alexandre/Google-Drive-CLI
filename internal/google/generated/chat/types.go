// Google Chat API
//
// Code generated from Google Discovery API. DO NOT EDIT.

package chat

// An access permission setting.
type AccessPermissionSetting struct {
	Principals []Principal `json:"principals,omitempty\"` // Optional. Unordered list. Allowed principals for this permission.

}

// Access permission settings for a space.
type AccessPermissionSettings struct {
	DiscoverSpaceSetting AccessPermissionSetting `json:"discoverSpaceSetting,omitempty\"` // Optional. Access permission setting for discovering the space.

	JoinSpaceSetting AccessPermissionSetting `json:"joinSpaceSetting,omitempty\"` // Optional. Access permission setting for joining the space.

	ViewSpaceMembershipSetting AccessPermissionSetting `json:"viewSpaceMembershipSetting,omitempty\"` // Optional. Access permission setting for viewing space membership. Must be specified together with `PermissionSettings.view_space_membership` in the update mask and request body when updating who can view space membership. When granting view access to a target audience, you must also grant `PermissionSettings.view_space_membership` to all members in the same request. To remove an existing target audience (for example, to restrict view access to space managers or assistant managers only), specify an empty `AccessPermissionSetting` (with no `principals`).

}

// Represents the [access setting](https://support.google.com/chat/answer/11971020) of the space.
type AccessSettings struct {
	AccessPermissionSettings AccessPermissionSettings `json:"accessPermissionSettings,omitempty\"` // Optional. Access permission settings for the space. To set the target audience when creating a space, specify the `accessSettings.audience` field in your request.

	AccessState string `json:"accessState,omitempty\"` // Output only. Indicates the access state of the space.

	Audience string `json:"audience,omitempty\"` // Optional. The resource name of the [target audience](https://support.google.com/a/answer/9934697) who can discover the space, join the space, and preview the messages in the space. If unset, only users or Google Groups who have been individually invited or added to the space can access it. For details, see [Make a space discoverable to a target audience](https://developers.google.com/workspace/chat/space-target-audience). Format: `audiences/{audience}` To use the default target audience for the Google Workspace organization, set to `audiences/default`. Reading the target audience supports: - [User authentication](https://developers.google.com/workspace/chat/authenticate-authorize-chat-user) - [App authentication](https://developers.google.com/workspace/chat/authenticate-authorize-chat-app) with [administrator approval](https://support.google.com/a?p=chat-app-auth) with the `chat.app.spaces` scope. This field is not populated when using the `chat.bot` scope with [app authentication](https://developers.google.com/workspace/chat/authenticate-authorize-chat-app). Setting the target audience requires [user authentication](https://developers.google.com/workspace/chat/authenticate-authorize-chat-user).

}

// One or more interactive widgets that appear at the bottom of a message. For details, see [Add interactive widgets at the bottom of a message](https://developers.google.com/workspace/chat/create-messages#add-accessory-widgets).
type AccessoryWidget struct {
	ButtonList GoogleAppsCardV1ButtonList `json:"buttonList,omitempty\"` // A list of buttons.

}

// List of string parameters to supply when the action method is invoked. For example, consider three snooze buttons: snooze now, snooze one day, snooze next week. You might use `action method = snooze()`, passing the snooze type and snooze time in the list of string parameters.
type ActionParameter struct {
	Key string `json:"key,omitempty\"` // The name of the parameter for the action script.

	Value string `json:"value,omitempty\"` // The value of the parameter.

}

// Parameters that a Chat app can use to configure how its response is posted.
type ActionResponse struct {
	DialogAction DialogAction `json:"dialogAction,omitempty\"` // Input only. A response to an interaction event related to a [dialog](https://developers.google.com/workspace/chat/dialogs). Must be accompanied by `ResponseType.Dialog`.

	TypeValue string `json:"type,omitempty\"` // Input only. The type of Chat app response.

	UpdatedWidget UpdatedWidget `json:"updatedWidget,omitempty\"` // Input only. The response of the updated widget.

	Url string `json:"url,omitempty\"` // Input only. URL for users to authenticate or configure. (Only for `REQUEST_CONFIG` response types.)

}

// Represents the status for a request to either invoke or submit a [dialog](https://developers.google.com/workspace/chat/dialogs).
type ActionStatus struct {
	StatusCode string `json:"statusCode,omitempty\"` // The status code.

	UserFacingMessage string `json:"userFacingMessage,omitempty\"` // The message to send users about the status of their request. If unset, a generic message based on the `status_code` is sent.

}

// Annotations can be associated with the plain-text body of the message or with chips that link to Google Workspace resources like Google Docs or Sheets with `start_index` and `length` of 0. To add basic formatting to a text message, see [Format text messages](https://developers.google.com/workspace/chat/format-messages). Example plain-text message body: ``` Hello @FooBot how are you!" ``` The corresponding annotations metadata: ``` "annotations":[{ "type":"USER_MENTION", "startIndex":6, "length":7, "userMention": { "user": { "name":"users/{user}", "displayName":"FooBot", "avatarUrl":"https://goo.gl/aeDtrS", "type":"BOT" }, "type":"MENTION" } }] ```
type Annotation struct {
	CustomEmojiMetadata CustomEmojiMetadata `json:"customEmojiMetadata,omitempty\"` // The metadata for a custom emoji.

	Length int `json:"length,omitempty\"` // Length of the substring in the plain-text message body this annotation corresponds to. If not present, indicates a length of 0.

	RichLinkMetadata RichLinkMetadata `json:"richLinkMetadata,omitempty\"` // The metadata for a rich link.

	SlashCommand SlashCommandMetadata `json:"slashCommand,omitempty\"` // The metadata for a slash command.

	StartIndex int `json:"startIndex,omitempty\"` // Start index (0-based, inclusive) in the plain-text message body this annotation corresponds to.

	TypeValue string `json:"type,omitempty\"` // The type of this annotation.

	UserMention UserMentionMetadata `json:"userMention,omitempty\"` // The metadata of user mention.

}

// Metadata about a [Chat app command](https://developers.google.com/workspace/chat/commands).
type AppCommandMetadata struct {
	AppCommandId int `json:"appCommandId,omitempty\"` // The ID for the command specified in the Chat API configuration.

	AppCommandType string `json:"appCommandType,omitempty\"` // The type of Chat app command.

}

// Request message for appending content to a stream message.
type AppendStreamMessageContentRequest struct {
	ChunkToken string `json:"chunkToken,omitempty\"` // Required. Token for appending the next chunk of content, obtained from the `next_chunk_token` field of the previous stream response.

	ProgressText string `json:"progressText,omitempty\"` // Optional. Updated plain-text progress status for the stream message. Maximum length is 250 characters. If omitted or empty, the existing `progress_text` is preserved.

	StreamContentChunks []StreamContentChunk `json:"streamContentChunks,omitempty\"` // Required. A list of chunks to append to the message.

}

// A GIF image that's specified by a URL.
type AttachedGif struct {
	Uri string `json:"uri,omitempty\"` // Output only. The URL that hosts the GIF image.

}

// An attachment in Google Chat.
type Attachment struct {
	AttachmentDataRef AttachmentDataRef `json:"attachmentDataRef,omitempty\"` // Optional. A reference to the attachment data. This field is used to create or update messages with attachments, or with the media API to download the attachment data.

	ContentName string `json:"contentName,omitempty\"` // Output only. The original file name for the content, not the full path.

	ContentType string `json:"contentType,omitempty\"` // Output only. The content type (MIME type) of the file.

	DownloadUri string `json:"downloadUri,omitempty\"` // Output only. The download URL which should be used to allow a human user to download the attachment. Chat apps shouldn't use this URL to download attachment content.

	DriveDataRef DriveDataRef `json:"driveDataRef,omitempty\"` // Output only. A reference to the Google Drive attachment. This field is used with the Google Drive API.

	Name string `json:"name,omitempty\"` // Identifier. Resource name of the attachment. Format: `spaces/{space}/messages/{message}/attachments/{attachment}`.

	Source string `json:"source,omitempty\"` // Output only. The source of the attachment.

	ThumbnailUri string `json:"thumbnailUri,omitempty\"` // Output only. The thumbnail URL which should be used to preview the attachment to a human user. Chat apps shouldn't use this URL to download attachment content.

}

// A reference to the attachment data.
type AttachmentDataRef struct {
	AttachmentUploadToken string `json:"attachmentUploadToken,omitempty\"` // Optional. Opaque token containing a reference to an uploaded attachment. Treated by clients as an opaque string and used to create or update Chat messages with attachments.

	ResourceName string `json:"resourceName,omitempty\"` // Optional. The resource name of the attachment data. This field is used with the media API to download the attachment data.

}

// A target audience in Google Chat. A target audience represents a group of users within a Google Workspace organization, defined by an administrator. Target audiences are used to configure access and visibility settings for resources, such as making a space discoverable to a specific group of users. For more details, see [Target audiences](https://support.google.com/a/answer/9934697) and [Make a space discoverable to a target audience](https://developers.google.com/workspace/chat/space-target-audience).
type Audience struct {
	Name string `json:"name,omitempty\"` // The resource name of the [target audience](https://support.google.com/a/answer/9934697) who can discover or join the space. For details, see [Make a space discoverable to a target audience](https://developers.google.com/workspace/chat/space-target-audience). Format: `audiences/{audience}` To use the default target audience for the Google Workspace organization, set to `audiences/default`.

}

// Represents a user's current availability information in Google Chat, including their state (for example, Active, Away, Do Not Disturb) and any custom status.
type Availability struct {
	CustomStatus CustomStatus `json:"customStatus,omitempty\"` // Optional. The user's custom status.

	DoNotDisturbMetadata DoNotDisturbMetadata `json:"doNotDisturbMetadata,omitempty\"` // Output only. Metadata if the user state is set to DO_NOT_DISTURB.

	Name string `json:"name,omitempty\"` // Identifier. Resource name of the user's availability. Format: `users/{user}/availability` `{user}` is the id for the Person in the People API or Admin SDK directory API. For example, `users/123456789`. The user's email address or `me` can also be used as an alias to refer to the caller. For example, `users/user@example.com` or `users/me`.

	State string `json:"state,omitempty\"` // Output only. The user's current availability state.

}

// An avatar.
type Avatar struct {
	Emoji Emoji `json:"emoji,omitempty\"` // An emoji that represents the avatar. Only Unicode emojis are supported.

}

// A button. Can be a text button or an image button.
type Button struct {
	ImageButton ImageButton `json:"imageButton,omitempty\"` // A button with image and `onclick` action.

	TextButton TextButton `json:"textButton,omitempty\"` // A button with text and `onclick` action.

}

// Data for Calendar event links.
type CalendarEventLinkData struct {
	CalendarId string `json:"calendarId,omitempty\"` // The [Calendar identifier](https://developers.google.com/workspace/calendar/api/v3/reference/calendars) of the linked Calendar.

	EventId string `json:"eventId,omitempty\"` // The [Event identifier](https://developers.google.com/workspace/calendar/api/v3/reference/events) of the linked Calendar event.

}

// Command for cancelling an active stream message.
type CancelStream struct {
	StreamMessage string `json:"streamMessage,omitempty\"` // Required. The resource name of the stream message on which the cancel command was performed. Format: `spaces/{space}/streamMessages/{stream_message}`

}

// A card is a UI element that can contain UI widgets such as text and images.
type Card struct {
	CardActions []CardAction `json:"cardActions,omitempty\"` // The actions of this card.

	Header CardHeader `json:"header,omitempty\"` // The header of the card. A header usually contains a title and an image.

	Name string `json:"name,omitempty\"` // Name of the card.

	Sections []Section `json:"sections,omitempty\"` // Sections are separated by a line divider.

}

// A card action is the action associated with the card. For an invoice card, a typical action would be: delete invoice, email invoice or open the invoice in browser. Not supported by Google Chat apps.
type CardAction struct {
	ActionLabel string `json:"actionLabel,omitempty\"` // The label used to be displayed in the action menu item.

	OnClick OnClick `json:"onClick,omitempty\"` // The onclick action for this action item.

}

type CardHeader struct {
	ImageStyle string `json:"imageStyle,omitempty\"` // The image's type (for example, square border or circular border).

	ImageUrl string `json:"imageUrl,omitempty\"` // The URL of the image in the card header.

	Subtitle string `json:"subtitle,omitempty\"` // The subtitle of the card header.

	Title string `json:"title,omitempty\"` // The title must be specified. The header has a fixed height: if both a title and subtitle is specified, each takes up one line. If only the title is specified, it takes up both lines.

}

// A [card](https://developers.google.com/workspace/chat/api/reference/rest/v1/cards) in a Google Chat message. Chat apps can create cards with [app authentication](https://developers.google.com/workspace/chat/authenticate-authorize-chat-app). As part of the [Developer Preview Program](https://developers.google.com/workspace/preview), if your Chat app [authenticates as a user](https://developers.google.com/workspace/chat/authenticate-authorize-chat-user), it can create card messages. If your Chat app is not part of Developer Preview Program, it can't create cards with user authentication. To learn how to create a message that contains cards, see [Send a message](https://developers.google.com/workspace/chat/create-messages). [Card builder](https://addons.gsuite.google.com/uikit/builder)
type CardWithId struct {
	Card GoogleAppsCardV1Card `json:"card,omitempty\"` // A card. Maximum size is 32 KB.

	CardId string `json:"cardId,omitempty\"` // Required if the message contains multiple cards. A unique identifier for a card in a message.

	OwnerUser User `json:"ownerUser,omitempty\"` // Output only. The app that owns the card.

}

// JSON payload of error messages. If the Cloud Logging API is enabled, these error messages are logged to [Google Cloud Logging](https://cloud.google.com/logging/docs).
type ChatAppLogEntry struct {
	Deployment string `json:"deployment,omitempty\"` // The deployment that caused the error. For Chat apps built in Apps Script, this is the deployment ID defined by Apps Script.

	DeploymentFunction string `json:"deploymentFunction,omitempty\"` // The unencrypted `callback_method` name that was running when the error was encountered.

	Error Status `json:"error,omitempty\"` // The error code and message.

}

// For a `SelectionInput` widget that uses a multiselect menu, a data source from Google Chat. The data source populates selection items for the multiselect menu. For example, a user can select Google Chat spaces that they're a member of. [Google Chat apps](https://developers.google.com/workspace/chat):
type ChatClientDataSourceMarkup struct {
	SpaceDataSource SpaceDataSource `json:"spaceDataSource,omitempty\"` // Google Chat spaces that the user is a member of.

}

// Data for Chat space links.
type ChatSpaceLinkData struct {
	Message string `json:"message,omitempty\"` // The message of the linked Chat space resource. Format: `spaces/{space}/messages/{message}`

	Space string `json:"space,omitempty\"` // The space of the linked Chat space resource. Format: `spaces/{space}`

	Thread string `json:"thread,omitempty\"` // The thread of the linked Chat space resource. Format: `spaces/{space}/threads/{thread}`

}

// Citations are inline references that can provide users more detailed information about the inline reference. Corresponding inline citations should be present in the message text in a markup format of `{text}`. Citations are only supported when the message's `markup_syntax` is set to `MARKDOWN`. Unreferenced citations in `Elements.citations` (those without a matching “ tag in the message text) are ignored and do not cause the message to be rejected.
type Citation struct {
	CitedSources []CitedSource `json:"citedSources,omitempty\"` // Optional. A list of sources that are relevant to the citation. Sources are displayed in the citation hover card.

	Id string `json:"id,omitempty\"` // Required. The ID of the citation. This ID is defined by the app creating the citation and must match the `data-id` attribute of the `` tag in the message text. Must contain only ASCII letters and numbers, and less than 63 characters.

}

// A reference to a source of information.
type CitedSource struct {
	Footer Footer `json:"footer,omitempty\"` // Optional. Additional information to show alongside the snippet in the form of a footer.

	Snippet Snippet `json:"snippet,omitempty\"` // Optional. Snippet containing information directly from the source.

	Title string `json:"title,omitempty\"` // Required. The plaintext title of the `CitedSource`. Does not support markdown format.

	Uri string `json:"uri,omitempty\"` // Required. The URI pointing to the resource referenced by this `CitedSource`.

}

// Represents a color in the RGBA color space. This representation is designed for simplicity of conversion to and from color representations in various languages over compactness. For example, the fields of this representation can be trivially provided to the constructor of `java.awt.Color` in Java; it can also be trivially provided to UIColor's `+colorWithRed:green:blue:alpha` method in iOS; and, with just a little work, it can be easily formatted into a CSS `rgba()` string in JavaScript. This reference page doesn't have information about the absolute color space that should be used to interpret the RGB value—for example, sRGB, Adobe RGB, DCI-P3, and BT.2020. By default, applications should assume the sRGB color space. When color equality needs to be decided, implementations, unless documented otherwise, treat two colors as equal if all their red, green, blue, and alpha values each differ by at most `1e-5`. Example (Java): import com.google.type.Color; // ... public static java.awt.Color fromProto(Color protocolor) { float alpha = protocolor.hasAlpha() ? protocolor.getAlpha().getValue() : 1.0; return new java.awt.Color( protocolor.getRed(), protocolor.getGreen(), protocolor.getBlue(), alpha); } public static Color toProto(java.awt.Color color) { float red = (float) color.getRed(); float green = (float) color.getGreen(); float blue = (float) color.getBlue(); float denominator = 255.0; Color.Builder resultBuilder = Color .newBuilder() .setRed(red / denominator) .setGreen(green / denominator) .setBlue(blue / denominator); int alpha = color.getAlpha(); if (alpha != 255) { result.setAlpha( FloatValue .newBuilder() .setValue(((float) alpha) / denominator) .build()); } return resultBuilder.build(); } // ... Example (iOS / Obj-C): // ... static UIColor* fromProto(Color* protocolor) { float red = [protocolor red]; float green = [protocolor green]; float blue = [protocolor blue]; FloatValue* alpha_wrapper = [protocolor alpha]; float alpha = 1.0; if (alpha_wrapper != nil) { alpha = [alpha_wrapper value]; } return [UIColor colorWithRed:red green:green blue:blue alpha:alpha]; } static Color* toProto(UIColor* color) { CGFloat red, green, blue, alpha; if (![color getRed:&red green:&green blue:&blue alpha:&alpha]) { return nil; } Color* result = [[Color alloc] init]; [result setRed:red]; [result setGreen:green]; [result setBlue:blue]; if (alpha <= 0.9999) { [result setAlpha:floatWrapperWithValue(alpha)]; } [result autorelease]; return result; } // ... Example (JavaScript): // ... var protoToCssColor = function(rgb_color) { var redFrac = rgb_color.red || 0.0; var greenFrac = rgb_color.green || 0.0; var blueFrac = rgb_color.blue || 0.0; var red = Math.floor(redFrac * 255); var green = Math.floor(greenFrac * 255); var blue = Math.floor(blueFrac * 255); if (!('alpha' in rgb_color)) { return rgbToCssColor(red, green, blue); } var alphaFrac = rgb_color.alpha.value || 0.0; var rgbParams = [red, green, blue].join(','); return ['rgba(', rgbParams, ',', alphaFrac, ')'].join(”); }; var rgbToCssColor = function(red, green, blue) { var rgbNumber = new Number((red << 16) | (green << 8) | blue); var hexString = rgbNumber.toString(16); var missingZeros = 6 - hexString.length; var resultBuilder = ['#']; for (var i = 0; i < missingZeros; i++) { resultBuilder.push('0'); } resultBuilder.push(hexString); return resultBuilder.join(”); }; // ...
type Color struct {
	Alpha float64 `json:"alpha,omitempty\"` // The fraction of this color that should be applied to the pixel. That is, the final pixel color is defined by the equation: `pixel color = alpha * (this color) + (1.0 - alpha) * (background color)` This means that a value of 1.0 corresponds to a solid color, whereas a value of 0.0 corresponds to a completely transparent color. This uses a wrapper message rather than a simple float scalar so that it is possible to distinguish between a default value and the value being unset. If omitted, this color object is rendered as a solid color (as if the alpha value had been explicitly given a value of 1.0).

	Blue float64 `json:"blue,omitempty\"` // The amount of blue in the color as a value in the interval [0, 1].

	Green float64 `json:"green,omitempty\"` // The amount of green in the color as a value in the interval [0, 1].

	Red float64 `json:"red,omitempty\"` // The amount of red in the color as a value in the interval [0, 1].

}

// Request message for committing a stream message.
type CommitStreamMessageRequest struct {
	ChunkToken string `json:"chunkToken,omitempty\"` // Required. Token for committing the stream message, obtained from the `next_chunk_token` field of the previous stream response.

	StreamContentChunks []StreamContentChunk `json:"streamContentChunks,omitempty\"` // Optional. Any final chunks to append before finalizing the message.

}

// Response message for committing a stream message.
type CommitStreamMessageResponse struct {
	Message Message `json:"message,omitempty\"` // The finalized message.

}

// The common event object is the portion of the overall event object that carries general, host-independent information to the add-on from the user's client. This information includes details such as the user's locale, host app, and platform. In addition to homepage and contextual triggers, add-ons construct and pass event objects to [action callback functions](https://developers.google.com/workspace/add-ons/concepts/actions#callback_functions) when the user interacts with widgets. Your add-on's callback function can query the common event object to determine the contents of open widgets in the user's client. For example, your add-on can locate the text a user has entered into a [TextInput](https://developers.google.com/apps-script/reference/card-service/text-input) widget in the `eventObject.commentEventObject.formInputs` object. For Chat apps, the name of the function that the user invoked when interacting with a widget.
type CommonEventObject struct {
	FormInputs map[string]interface{} `json:"formInputs,omitempty\"` // A map containing the current values of the widgets in the displayed card. The map keys are the string `name` values assigned to each input widget (such as `TextInput.name`, `SelectionInput.name`, `DateTimePicker.name`, or `DecoratedText.SwitchControl.name`). The structure of the map value object is dependent on the widget type: **Note**: The following examples are formatted for Apps Script's V8 runtime. If you're using Rhino runtime, you must add `[""]` after the value. For example, instead of `e.commonEventObject.formInputs.employeeName.stringInputs.value[0]`, format the event object as `e.commonEventObject.formInputs.employeeName[""].stringInputs.value[0]`. To learn more about runtimes in Apps Script, see the [V8 Runtime Overview](https://developers.google.com/apps-script/guides/v8-runtime). * Single-valued widgets (for example, a `TextInput` widget, or a `SelectionInput` widget of type `DROPDOWN` or `RADIO_BUTTON`): a `StringInputs` object containing a single-element list (or an empty list if no selection is made). **Example**: for a text input widget with `employeeName` as its `name`, access the text input value with: `e.commonEventObject.formInputs.employeeName.stringInputs.value[0]`. * Multi-valued widgets (for example, a `SelectionInput` widget of type `CHECK_BOX`, `SWITCH`, or `MULTI_SELECT`): a `StringInputs` object containing the list of selected item `value` strings. **Example**: for a multi-value widget with `participants` as its `name`, access the value array with: `e.commonEventObject.formInputs.participants.stringInputs.value`. * **A `DecoratedText.SwitchControl` widget**: a `StringInputs` object. When `selected` is `true`, `stringInputs.value` contains the switch's `value` field (or `""` if `value` was not specified; if multiple switches share the same `name`, each selected switch's `value` is included in the list). When `selected` is `false`, the switch's `value` is omitted from `stringInputs.value`. * **A date-time picker (`DateTimePickerType.DATE_AND_TIME`)**: a [`DateTimeInput object`](https://developers.google.com/workspace/add-ons/concepts/event-objects#date-time-input). **Example**: For a picker with a `name` of `myDTPicker`, access the [`DateTimeInput`](https://developers.google.com/workspace/add-ons/concepts/event-objects#date-time-input) object using `e.commonEventObject.formInputs.myDTPicker.dateTimeInput`. * **A date-only picker (`DateTimePickerType.DATE_ONLY`)**: a [`DateInput object`](https://developers.google.com/workspace/add-ons/concepts/event-objects#date-input). **Example**: For a picker with a `name` of `myDatePicker`, access the [`DateInput`](https://developers.google.com/workspace/add-ons/concepts/event-objects#date-input) object using `e.commonEventObject.formInputs.myDatePicker.dateInput`. * **A time-only picker (`DateTimePickerType.TIME_ONLY`)**: a [`TimeInput object`](https://developers.google.com/workspace/add-ons/concepts/event-objects#time-input). **Example**: For a picker with a `name` of `myTimePicker`, access the [`TimeInput`](https://developers.google.com/workspace/add-ons/concepts/event-objects#time-input) object using `e.commonEventObject.formInputs.myTimePicker.timeInput`.

	HostApp string `json:"hostApp,omitempty\"` // Indicates the host app the add-on is active in when the event object is generated. Possible values include the following: * `GMAIL` * `CALENDAR` * `DRIVE` * `DOCS` * `SHEETS` * `SLIDES` * `CHAT`

	InvokedFunction string `json:"invokedFunction,omitempty\"` // Name of the function to invoke. This field doesn't populate for Google Workspace Add-ons that extend Google Chat. Instead, to receive function data like identifiers, add-ons that extend Chat should use the `parameters` field. See [Build interactive interfaces for Chat apps](https://developers.google.com/workspace/add-ons/chat/build).

	Parameters map[string]interface{} `json:"parameters,omitempty\"` // Any additional parameters you supply to an action using [`actionParameters`](https://developers.google.com/workspace/add-ons/reference/rpc/google.apps.card.v1#google.apps.card.v1.Action.ActionParameter) or [`Action.setParameters()`](https://developers.google.com/apps-script/reference/card-service/action#setparametersparameters). In addition to developer-supplied parameters, the system populates the following keys for specific widget interactions: * `autocomplete_widget_query`: **Developer Preview:** For [add-ons that extend Google Chat](https://developers.google.com/workspace/add-ons/chat), when users type in a `SelectionInput` configured with an `external_data_source`, the value of `event.commonEventObject.parameters["autocomplete_widget_query"]` contains the user's query string. You can use this value to query a database and suggest selectable items to users as they type. For details, see [Collect and process information from Google Chat users](https://developers.google.com/workspace/add-ons/chat/collect-information). * `grid_item_identifier`: When a user clicks a `GridItem` inside a `Grid` widget that has an `on_click` callback, the clicked item's `GridItem.id` is passed in `event.commonEventObject.parameters["grid_item_identifier"]`.

	Platform string `json:"platform,omitempty\"` // The platform enum which indicates the platform where the event originates (`WEB`, `IOS`, or `ANDROID`). Not supported by Chat apps.

	TimeZone TimeZone `json:"timeZone,omitempty\"` // **Disabled by default.** The timezone ID and offset from Coordinated Universal Time (UTC). To turn on this field, you must set `addOns.common.useLocaleFromApp` to `true` in your add-on's manifest. Your add-on's scope list must also include `https://www.googleapis.com/auth/script.locale`. See [Accessing user locale and timezone](https://developers.google.com/workspace/add-ons/how-tos/access-user-locale) for more details. Only supported for the event types [`CARD_CLICKED`](https://developers.google.com/chat/api/reference/rest/v1/EventType#ENUM_VALUES.CARD_CLICKED) and [`SUBMIT_DIALOG`](https://developers.google.com/chat/api/reference/rest/v1/DialogEventType#ENUM_VALUES.SUBMIT_DIALOG).

	UserLocale string `json:"userLocale,omitempty\"` // **Disabled by default.** The user's language and country/region identifier in the format of [ISO 639](https://wikipedia.org/wiki/ISO_639_macrolanguage) language code-[ISO 3166](https://wikipedia.org/wiki/ISO_3166) country/region code. For example, `en-US`. To turn on this field, you must set `addOns.common.useLocaleFromApp` to `true` in your add-on's manifest. Your add-on's scope list must also include `https://www.googleapis.com/auth/script.locale`. See [Accessing user locale and timezone](https://developers.google.com/workspace/add-ons/how-tos/access-user-locale) for more details.

}

// Request message for completing the import process for a space.
type CompleteImportSpaceRequest struct {
}

// Response message for completing the import process for a space.
type CompleteImportSpaceResponse struct {
	Space Space `json:"space,omitempty\"` // The import mode space.

}

// Represents a [custom emoji](https://support.google.com/chat/answer/12800149).
type CustomEmoji struct {
	EmojiName string `json:"emojiName,omitempty\"` // Optional. Immutable. User-provided name for the custom emoji, which is unique within the organization. Required when the custom emoji is created, output only otherwise. Emoji names must start and end with colons, must be lowercase and can only contain alphanumeric characters, hyphens, and underscores. Hyphens and underscores should be used to separate words and cannot be used consecutively. Example: `:valid-emoji-name:`

	Name string `json:"name,omitempty\"` // Identifier. The resource name of the custom emoji, assigned by the server. Format: `customEmojis/{customEmoji}`

	Payload CustomEmojiPayload `json:"payload,omitempty\"` // Optional. Input only. Payload data. Required when the custom emoji is created.

	TemporaryImageUri string `json:"temporaryImageUri,omitempty\"` // Output only. A temporary image URL for the custom emoji, valid for at least 10 minutes. Note that this is not populated in the response when the custom emoji is created.

	Uid string `json:"uid,omitempty\"` // Output only. Unique key for the custom emoji resource.

}

// Annotation metadata for custom emoji.
type CustomEmojiMetadata struct {
	CustomEmoji CustomEmoji `json:"customEmoji,omitempty\"` // The custom emoji.

}

// Payload data for the custom emoji.
type CustomEmojiPayload struct {
	FileContent string `json:"fileContent,omitempty\"` // Required. Input only. The image used for the custom emoji. The payload must be under 256 KB and the dimension of the image must be square and between 64 and 500 pixels. The restrictions are subject to change.

	Filename string `json:"filename,omitempty\"` // Required. Input only. The image file name. Supported file extensions: `.png`, `.jpg`, `.gif`.

}

// Represents a user's custom status in Google Chat. This includes a short text message with an optional emoji that a user sets to give more context about their availability.
type CustomStatus struct {
	Emoji Emoji `json:"emoji,omitempty\"` // Required. The emoji of the custom status. Only Unicode emojis are supported; custom emojis are not supported.

	ExpireTime string `json:"expireTime,omitempty\"` // The timestamp when the custom status expires.

	Text string `json:"text,omitempty\"` // Required. The text of the custom status. This will be a string with maximum length of 64.

	Ttl string `json:"ttl,omitempty\"` // Input only. The time-to-live duration after which the custom status expires.

}

// Date input values.
type DateInput struct {
	MsSinceEpoch int64 `json:"msSinceEpoch,omitempty\"` // Time since epoch time, in milliseconds.

}

// Date and time input values.
type DateTimeInput struct {
	HasDate bool `json:"hasDate,omitempty\"` // Whether the `datetime` input includes a calendar date.

	HasTime bool `json:"hasTime,omitempty\"` // Whether the `datetime` input includes a timestamp.

	MsSinceEpoch int64 `json:"msSinceEpoch,omitempty\"` // Time since epoch time, in milliseconds.

}

// Information about a deleted message. A message is deleted when `delete_time` is set.
type DeletionMetadata struct {
	DeletionType string `json:"deletionType,omitempty\"` // Indicates who deleted the message.

}

// A Google Chat app interaction event that represents and contains data about a user's interaction with a Chat app. To configure your Chat app to receive interaction events, see [Receive and respond to user interactions](https://developers.google.com/workspace/chat/receive-respond-interactions). In addition to receiving events from user interactions, Chat apps can receive events about changes to spaces, such as when a new member is added to a space. To learn about space events, see [Work with events from Google Chat](https://developers.google.com/workspace/chat/events-overview). Warning: This event object is only used for [Chat apps that aren't add-ons](https://developers.google.com/workspace/chat/receive-respond-interactions#not-add-on-interaction-events). If your Chat app is built as a [Google Workspace add-on](https://developers.google.com/workspace/add-ons/chat/build), instead see [Add-on event objects](https://developers.google.com/workspace/add-ons/concepts/event-objects#chat-event-object) in the add-ons documentation. To confirm which type of event your app receives, see [Determine your event type](https://developers.google.com/workspace/chat/receive-respond-interactions#determine-event-type).
type DeprecatedEvent struct {
	Action FormAction `json:"action,omitempty\"` // For `CARD_CLICKED` interaction events, the form action data associated when a user clicks a card or dialog. To learn more, see [Read form data input by users on cards](https://developers.google.com/workspace/chat/read-form-data).

	AppCommandMetadata AppCommandMetadata `json:"appCommandMetadata,omitempty\"` // Metadata about a Chat app command.

	Common CommonEventObject `json:"common,omitempty\"` // Represents information about the user's client, such as locale, host app, and platform. For Chat apps, `CommonEventObject` includes information submitted by users interacting with [dialogs](https://developers.google.com/workspace/chat/dialogs), like data entered on a card.

	ConfigCompleteRedirectUrl string `json:"configCompleteRedirectUrl,omitempty\"` // This URL is populated for `MESSAGE`, `ADDED_TO_SPACE`, and `APP_COMMAND` interaction events. After completing an authorization or configuration flow outside of Google Chat, users must be redirected to this URL to signal to Google Chat that the authorization or configuration flow was successful. For more information, see [Connect a Chat app with other services and tools](https://developers.google.com/workspace/chat/connect-web-services-tools).

	DialogEventType string `json:"dialogEventType,omitempty\"` // The type of [dialog](https://developers.google.com/workspace/chat/dialogs) interaction event received.

	EventTime string `json:"eventTime,omitempty\"` // The timestamp indicating when the interaction event occurred.

	IsDialogEvent bool `json:"isDialogEvent,omitempty\"` // For `CARD_CLICKED` and `MESSAGE` interaction events, whether the user is interacting with or about to interact with a [dialog](https://developers.google.com/workspace/chat/dialogs).

	Message Message `json:"message,omitempty\"` // For `ADDED_TO_SPACE`, `CARD_CLICKED`, and `MESSAGE` interaction events, the message that triggered the interaction event, if applicable.

	Space Space `json:"space,omitempty\"` // The space in which the user interacted with the Chat app.

	SystemCommandMetadata SystemCommandMetadata `json:"systemCommandMetadata,omitempty\"` // Metadata about a system command triggered by a user, such as cancelling an active stream message.

	Thread Thread `json:"thread,omitempty\"` // The thread in which the user interacted with the Chat app. This could be in a new thread created by a newly sent message. This field is populated if the interaction event is associated with a specific message or thread.

	ThreadKey string `json:"threadKey,omitempty\"` // The Chat app-defined key for the thread related to the interaction event. See [`spaces.messages.thread.threadKey`](/chat/api/reference/rest/v1/spaces.messages#Thread.FIELDS.thread_key) for more information.

	Token string `json:"token,omitempty\"` // A secret value that legacy Chat apps can use to verify if a request is from Google. Google randomly generates the token, and its value remains static. You can obtain, revoke, or regenerate the token from the [Chat API configuration page](https://console.cloud.google.com/apis/api/chat.googleapis.com/hangouts-chat) in the Google Cloud Console. Modern Chat apps don't use this field. It is absent from API responses and the [Chat API configuration page](https://console.cloud.google.com/apis/api/chat.googleapis.com/hangouts-chat).

	TypeValue string `json:"type,omitempty\"` // The [type](/workspace/chat/api/reference/rest/v1/EventType) of user interaction with the Chat app, such as `MESSAGE` or `ADDED_TO_SPACE`.

	User User `json:"user,omitempty\"` // The user that interacted with the Chat app.

}

// Wrapper around the card body of the dialog.
type Dialog struct {
	Body GoogleAppsCardV1Card `json:"body,omitempty\"` // Input only. Body of the dialog, which is rendered in a modal.

}

// Contains a [dialog](https://developers.google.com/workspace/chat/dialogs) and request status code.
type DialogAction struct {
	ActionStatus ActionStatus `json:"actionStatus,omitempty\"` // Input only. Status for a request to either invoke or submit a [dialog](https://developers.google.com/workspace/chat/dialogs). Displays a status and message to users, if necessary. For example, in case of an error or success.

	Dialog Dialog `json:"dialog,omitempty\"` // Input only. [Dialog](https://developers.google.com/workspace/chat/dialogs) for the request.

}

// Metadata associated with the `DO_NOT_DISTURB` availability state, specifying when the state is set to expire.
type DoNotDisturbMetadata struct {
	ExpirationTime string `json:"expirationTime,omitempty\"` // Output only. Timestamp until which the user should be marked as DO_NOT_DISTURB. This can be maximum of 1 year in the future.

}

// A reference to the data of a drive attachment.
type DriveDataRef struct {
	DriveFileId string `json:"driveFileId,omitempty\"` // The ID for the drive file. Use with the Drive API.

}

// Data for Google Drive links.
type DriveLinkData struct {
	DriveDataRef DriveDataRef `json:"driveDataRef,omitempty\"` // A [DriveDataRef](https://developers.google.com/workspace/chat/api/reference/rest/v1/spaces.messages.attachments#drivedataref) which references a Google Drive file.

	MimeType string `json:"mimeType,omitempty\"` // The mime type of the linked Google Drive resource.

}

// Elements are additional message components, including inline `citations` (where each citation is associated with a specific portion of the message text) and `cited_sources` (which are general references used to generate the response and are not directly linked to specific segments of the text). Both `citations` and `cited_sources` can be provided as input when creating or updating a message and are populated on output when reading a message.
type Elements struct {
	Citations []Citation `json:"citations,omitempty\"` // Optional. A list of inline citations referenced within the message text (via `` tags) that render as interactive hover cards.

	CitedSources []CitedSource `json:"citedSources,omitempty\"` // Optional. A list of sources to be displayed under the message as footer links. These are not referenced inline. For inline references, use `citations`.

	Steps Steps `json:"steps,omitempty\"` // Optional. A component that displays the steps taken by a Chat app to generate the message.

}

// An object encapsulating different ways of representing an image. Currently supported representations: * An image fetched from a URI. Additional representations might be supported in the future.
type ElementsImage struct {
	ImageUri string `json:"imageUri,omitempty\"` // Required. The URI of the image. Must be a publicly accessible URI so that Chat can fetch and display it.

}

// An emoji that is used as a reaction to a message or as a space avatar.
type Emoji struct {
	CustomEmoji CustomEmoji `json:"customEmoji,omitempty\"` // A custom emoji.

	Unicode string `json:"unicode,omitempty\"` // Optional. A basic emoji represented by a unicode string.

}

// The number of users and Chat apps that reacted to a message with a specific emoji.
type EmojiReactionSummary struct {
	Emoji Emoji `json:"emoji,omitempty\"` // Output only. Emoji associated with the reactions.

	ReactionCount int `json:"reactionCount,omitempty\"` // Output only. The total number of reactions using the associated emoji.

}

// A generic empty message that you can re-use to avoid defining duplicated empty messages in your APIs. A typical example is to use it as the request or the response type of an API method. For instance: service Foo { rpc Bar(google.protobuf.Empty) returns (google.protobuf.Empty); }
type Empty struct {
}

// A response containing group chat spaces with exactly the calling user and the requested users.
type FindGroupChatsResponse struct {
	NextPageToken string `json:"nextPageToken,omitempty\"` // A token that you can send as `pageToken` to retrieve the next page of results. If empty, there are no subsequent pages.

	Spaces []Space `json:"spaces,omitempty\"` // List of spaces in the requested (or first) page.

}

// A footer for a source, used for attribution.
type Footer struct {
	Text string `json:"text,omitempty\"` // Optional. The plaintext to display in the footer. Does not support markdown format.

}

// A form action describes the behavior when the form is submitted. For example, you can invoke Apps Script to handle the form.
type FormAction struct {
	ActionMethodName string `json:"actionMethodName,omitempty\"` // The method name is used to identify which part of the form triggered the form submission. This information is echoed back to the Chat app as part of the card click event. You can use the same method name for several elements that trigger a common behavior.

	Parameters []ActionParameter `json:"parameters,omitempty\"` // List of action parameters.

}

// Metadata about the source space from which a message was forwarded.
type ForwardedMetadata struct {
	Space string `json:"space,omitempty\"` // Output only. The resource name of the source space. Format: spaces/{space}

	SpaceDisplayName string `json:"spaceDisplayName,omitempty\"` // Output only. The display name of the source space or DM at the time of forwarding. For `SPACE`, this is the space name. For `DIRECT_MESSAGE`, this is the other participant's name (e.g., "User A"). For `GROUP_CHAT`, this is a generated name based on members' first names, limited to 5 including the creator (e.g., "User A, User B").

}

// An action that describes the behavior when the form is submitted. For example, you can invoke an Apps Script script to handle the form. If the action is triggered, the form values are sent to the server. [Google Workspace add-ons and Chat apps](https://developers.google.com/workspace/extend):
type GoogleAppsCardV1Action struct {
	AllWidgetsAreRequired bool `json:"allWidgetsAreRequired,omitempty\"` // Optional. If this is true, then all widgets are considered required by this action. [Google Workspace add-ons and Chat apps](https://developers.google.com/workspace/extend):

	Function string `json:"function,omitempty\"` // A custom function to invoke when the containing element is clicked or otherwise activated. For example usage, see [Read form data](https://developers.google.com/workspace/chat/read-form-data).

	Interaction string `json:"interaction,omitempty\"` // Optional. Required when opening a [dialog](https://developers.google.com/workspace/chat/dialogs). What to do in response to an interaction with a user, such as a user clicking a button in a card message. If unspecified, the app responds by executing an `action`—like opening a link or running a function—as normal. By specifying an `interaction`, the app can respond in special interactive ways. For example, by setting `interaction` to `OPEN_DIALOG`, the app can open a [dialog](https://developers.google.com/workspace/chat/dialogs). When specified, a loading indicator isn't shown. If specified for an add-on, the entire card is stripped and nothing is shown in the client. [Google Chat apps](https://developers.google.com/workspace/chat):

	LoadIndicator string `json:"loadIndicator,omitempty\"` // Specifies the loading indicator that the action displays while making the call to the action.

	Parameters []GoogleAppsCardV1ActionParameter `json:"parameters,omitempty\"` // List of action parameters.

	PersistValues bool `json:"persistValues,omitempty\"` // Indicates whether form values persist after the action. The default value is `false`. If `true`, form values remain after the action is triggered. To let the user make changes while the action is being processed, set [`LoadIndicator`](https://developers.google.com/workspace/add-ons/reference/rpc/google.apps.card.v1#loadindicator) to `NONE`. For [card messages](https://developers.google.com/workspace/chat/api/guides/v1/messages/create#create) in Chat apps, you must also set the action's [`ResponseType`](https://developers.google.com/workspace/chat/api/reference/rest/v1/spaces.messages#responsetype) to `UPDATE_MESSAGE` and use the same [`card_id`](https://developers.google.com/workspace/chat/api/reference/rest/v1/spaces.messages#CardWithId) from the card that contained the action. If `false`, the form values are cleared when the action is triggered. To prevent the user from making changes while the action is being processed, set [`LoadIndicator`](https://developers.google.com/workspace/add-ons/reference/rpc/google.apps.card.v1#loadindicator) to `SPINNER`.

	RequiredWidgets []string `json:"requiredWidgets,omitempty\"` // Optional. Fill this list with the names of widgets that this Action needs for a valid submission. If the widgets listed here don't have a value when this Action is invoked, the form submission is aborted. [Google Workspace add-ons and Chat apps](https://developers.google.com/workspace/extend):

}

// List of string parameters to supply when the action method is invoked. For example, consider three snooze buttons: snooze now, snooze one day, or snooze next week. You might use `action method = snooze()`, passing the snooze type and snooze time in the list of string parameters. To learn more, see [`CommonEventObject`](https://developers.google.com/workspace/chat/api/reference/rest/v1/Event#commoneventobject). [Google Workspace add-ons and Chat apps](https://developers.google.com/workspace/extend):
type GoogleAppsCardV1ActionParameter struct {
	Key string `json:"key,omitempty\"` // The name of the parameter for the action script.

	Value string `json:"value,omitempty\"` // The value of the parameter.

}

// The style options for the border of a card or widget, including the border type and color. [Google Workspace add-ons and Chat apps](https://developers.google.com/workspace/extend):
type GoogleAppsCardV1BorderStyle struct {
	CornerRadius int `json:"cornerRadius,omitempty\"` // The corner radius for the border.

	StrokeColor Color `json:"strokeColor,omitempty\"` // The colors to use when the type is `BORDER_TYPE_STROKE`. To set the stroke color, specify a value for the `red`, `green`, and `blue` fields. The value must be a float number between 0 and 1 based on the RGB color value, where `0` (0/255) represents the absence of color and `1` (255/255) represents the maximum intensity of the color. For example, the following sets the color to red at its maximum intensity: ``` "color": { "red": 1, "green": 0, "blue": 0 } ``` The `alpha` field is unavailable for stroke color. If specified, this field is ignored.

	TypeValue string `json:"type,omitempty\"` // The border type.

}

// A text, icon, or text and icon button that users can click. For an example in Google Chat apps, see [Add a button](https://developers.google.com/workspace/chat/design-interactive-card-dialog#add_a_button). To make an image a clickable button, specify an `Image` (not an `ImageComponent`) and set an `onClick` action. [Google Workspace add-ons and Chat apps](https://developers.google.com/workspace/extend):
type GoogleAppsCardV1Button struct {
	AltText string `json:"altText,omitempty\"` // The alternative text that's used for accessibility. Set descriptive text that lets users know what the button does. For example, if a button opens a hyperlink, you might write: "Opens a new browser tab and navigates to the Google Chat developer documentation at https://developers.google.com/workspace/chat".

	Color Color `json:"color,omitempty\"` // Optional. The color of the button. If set, the button `type` is set to `FILLED` and the color of `text` and `icon` fields are set to a contrasting color for readability. For example, if the button color is set to blue, any text or icons in the button are set to white. To set the button color, specify a value for the `red`, `green`, and `blue` fields. The value must be a float number between 0 and 1 based on the RGB color value, where `0` (0/255) represents the absence of color and `1` (255/255) represents the maximum intensity of the color. For example, the following sets the color to red at its maximum intensity: ``` "color": { "red": 1, "green": 0, "blue": 0 } ``` The `alpha` field is unavailable for button color. If specified, this field is ignored.

	Disabled bool `json:"disabled,omitempty\"` // If `true`, the button is displayed in an inactive state and doesn't respond to user actions.

	Icon GoogleAppsCardV1Icon `json:"icon,omitempty\"` // An icon displayed inside the button. If both `icon` and `text` are set, then the icon appears before the text.

	OnClick GoogleAppsCardV1OnClick `json:"onClick,omitempty\"` // Required. The action to perform when a user clicks the button, such as opening a hyperlink or running a custom function.

	Text string `json:"text,omitempty\"` // The text displayed inside the button.

	TypeValue string `json:"type,omitempty\"` // Optional. The type of a button. If unset, button type defaults to `OUTLINED`. If the `color` field is set, the button type is forced to `FILLED` and any value set for this field is ignored.

}

// A list of buttons layed out horizontally. For an example in Google Chat apps, see [Add a button](https://developers.google.com/workspace/chat/design-interactive-card-dialog#add_a_button). [Google Workspace add-ons and Chat apps](https://developers.google.com/workspace/extend):
type GoogleAppsCardV1ButtonList struct {
	Buttons []GoogleAppsCardV1Button `json:"buttons,omitempty\"` // An array of buttons.

}

// A card interface displayed in a Google Chat message or Google Workspace add-on. Cards support a defined layout, interactive UI elements like buttons, and rich media like images. Use cards to present detailed information, gather information from users, and guide users to take a next step. [Card builder](https://addons.gsuite.google.com/uikit/builder) To learn how to build cards, see the following documentation: * For Google Chat apps, see [Design the components of a card or dialog](https://developers.google.com/workspace/chat/design-components-card-dialog). * For Google Workspace add-ons, see [Card-based interfaces](https://developers.google.com/apps-script/add-ons/concepts/cards). Note: You can add up to 100 widgets per card. If a section's widgets push the total count above 100, that entire section and all following sections are ignored. This limit applies to both card messages and dialogs in Google Chat apps, and to cards in Google Workspace add-ons. **Example: Card message for a Google Chat app** ![Example contact card](https://developers.google.com/workspace/chat/images/card_api_reference.png) To create the sample card message in Google Chat, use the following JSON: ``` { "cardsV2": [ { "cardId": "unique-card-id", "card": { "header": { "title": "Sasha", "subtitle": "Software Engineer", "imageUrl": "https://developers.google.com/workspace/chat/images/quickstart-app-avatar.png", "imageType": "CIRCLE", "imageAltText": "Avatar for Sasha" }, "sections": [ { "header": "Contact Info", "collapsible": true, "uncollapsibleWidgetsCount": 1, "widgets": [ { "decoratedText": { "startIcon": { "knownIcon": "EMAIL" }, "text": "sasha@example.com" } }, { "decoratedText": { "startIcon": { "knownIcon": "PERSON" }, "text": "Online" } }, { "decoratedText": { "startIcon": { "knownIcon": "PHONE" }, "text": "+1 (555) 555-1234" } }, { "buttonList": { "buttons": [ { "text": "Share", "onClick": { "openLink": { "url": "https://example.com/share" } } }, { "text": "Edit", "onClick": { "action": { "function": "goToView", "parameters": [ { "key": "viewType", "value": "EDIT" } ] } } } ] } } ] } ] } } ] } ```
type GoogleAppsCardV1Card struct {
	CardActions []GoogleAppsCardV1CardAction `json:"cardActions,omitempty\"` // The card's actions. Actions are added to the card's toolbar menu. Supports up to 10 `CardAction` items. [Google Workspace add-ons](https://developers.google.com/workspace/add-ons): For example, the following JSON constructs a card action menu with `Settings` and `Send Feedback` options: ``` "cardActions": [ { "actionLabel": "Settings", "onClick": { "action": { "function": "goToView", "parameters": [ { "key": "viewType", "value": "SETTING" } ], "loadIndicator": "SPINNER" } } }, { "actionLabel": "Send Feedback", "onClick": { "openLink": { "url": "https://example.com/feedback" } } } ] ```

	DisplayStyle string `json:"displayStyle,omitempty\"` // In Google Workspace add-ons, sets the display properties of the `peekCardHeader`. [Google Workspace add-ons](https://developers.google.com/workspace/add-ons):

	ExpressionData []GoogleAppsCardV1ExpressionData `json:"expressionData,omitempty\"` // The expression data for the card. Available for Google Workspace add-ons that extend Google Workspace Studio. Unavailable for Google Chat apps.

	FixedFooter GoogleAppsCardV1CardFixedFooter `json:"fixedFooter,omitempty\"` // The fixed footer shown at the bottom of this card. Setting `fixedFooter` without specifying a `primaryButton` or a `secondaryButton` causes an error. For Chat apps, you can use fixed footers in [dialogs](https://developers.google.com/workspace/chat/dialogs), but not [card messages](https://developers.google.com/workspace/chat/create-messages#create). [Google Workspace add-ons and Chat apps](https://developers.google.com/workspace/extend):

	Header GoogleAppsCardV1CardHeader `json:"header,omitempty\"` // The header of the card. A header usually contains a leading image and a title. Headers always appear at the top of a card.

	Name string `json:"name,omitempty\"` // Name of the card. Used as a card identifier in card navigation. [Google Workspace add-ons](https://developers.google.com/workspace/add-ons):

	PeekCardHeader GoogleAppsCardV1CardHeader `json:"peekCardHeader,omitempty\"` // When displaying contextual content, the peek card header acts as a placeholder so that the user can navigate forward between the homepage cards and the contextual cards. [Google Workspace add-ons](https://developers.google.com/workspace/add-ons):

	SectionDividerStyle string `json:"sectionDividerStyle,omitempty\"` // The divider style between the header, sections and footer.

	Sections []GoogleAppsCardV1Section `json:"sections,omitempty\"` // Contains a collection of widgets. Each section has its own, optional header. Sections are visually separated by a line divider. For an example in Google Chat apps, see [Define a section of a card](https://developers.google.com/workspace/chat/design-components-card-dialog#define_a_section_of_a_card).

}

// A card action is the action associated with the card. For example, an invoice card might include actions such as delete invoice, email invoice, or open the invoice in a browser. [Google Workspace add-ons](https://developers.google.com/workspace/add-ons):
type GoogleAppsCardV1CardAction struct {
	ActionLabel string `json:"actionLabel,omitempty\"` // The label that displays as the action menu item.

	OnClick GoogleAppsCardV1OnClick `json:"onClick,omitempty\"` // The `onClick` action for this action item.

}

// A persistent (sticky) footer that that appears at the bottom of the card. Setting `fixedFooter` without specifying a `primaryButton` or a `secondaryButton` causes an error. For Chat apps, you can use fixed footers in [dialogs](https://developers.google.com/workspace/chat/dialogs), but not [card messages](https://developers.google.com/workspace/chat/create-messages#create). For an example in Google Chat apps, see [Add a persistent footer](https://developers.google.com/workspace/chat/design-components-card-dialog#add_a_persistent_footer). [Google Workspace add-ons and Chat apps](https://developers.google.com/workspace/extend):
type GoogleAppsCardV1CardFixedFooter struct {
	PrimaryButton GoogleAppsCardV1Button `json:"primaryButton,omitempty\"` // The primary button of the fixed footer. The button must be a text button with text and color set.

	SecondaryButton GoogleAppsCardV1Button `json:"secondaryButton,omitempty\"` // The secondary button of the fixed footer. The button must be a text button with text and color set. If `secondaryButton` is set, you must also set `primaryButton`.

}

// Represents a card header. For an example in Google Chat apps, see [Add a header](https://developers.google.com/workspace/chat/design-components-card-dialog#add_a_header). [Google Workspace add-ons and Chat apps](https://developers.google.com/workspace/extend):
type GoogleAppsCardV1CardHeader struct {
	ImageAltText string `json:"imageAltText,omitempty\"` // The alternative text of this image that's used for accessibility.

	ImageType string `json:"imageType,omitempty\"` // The shape used to crop the image. [Google Workspace add-ons and Chat apps](https://developers.google.com/workspace/extend):

	ImageUrl string `json:"imageUrl,omitempty\"` // The HTTPS URL of the image in the card header.

	Subtitle string `json:"subtitle,omitempty\"` // The subtitle of the card header. If specified, appears on its own line below the `title`.

	Title string `json:"title,omitempty\"` // Required. The title of the card header. The header has a fixed height: if both a title and subtitle are specified, each takes up one line. If only the title is specified, it takes up both lines.

}

// Rotates and displays a list of carousel cards in a slideshow format, with buttons navigating to the previous or next card. For example, this is a JSON representation of a carousel that contains three text paragraph widgets. ``` { "carouselCards": [ { "widgets": [ { "textParagraph": { "text": "First text paragraph in carousel" } } ] }, { "widgets": [ { "textParagraph": { "text": "Second text paragraph in carousel" } } ] }, { "widgets": [ { "textParagraph": { "text": "Third text paragraph in carousel" } } ] } ] } ``` [Google Chat apps](https://developers.google.com/workspace/chat):
type GoogleAppsCardV1Carousel struct {
	CarouselCards []GoogleAppsCardV1CarouselCard `json:"carouselCards,omitempty\"` // A list of cards included in the carousel.

}

// A card that can be displayed as a carousel item. [Google Chat apps](https://developers.google.com/workspace/chat):
type GoogleAppsCardV1CarouselCard struct {
	FooterWidgets []GoogleAppsCardV1NestedWidget `json:"footerWidgets,omitempty\"` // A list of widgets displayed at the bottom of the carousel card. The widgets are displayed in the order that they are specified.

	Widgets []GoogleAppsCardV1NestedWidget `json:"widgets,omitempty\"` // A list of widgets displayed in the carousel card. The widgets are displayed in the order that they are specified.

}

// A text, icon, or text and icon chip that users can click. [Google Workspace add-ons and Chat apps](https://developers.google.com/workspace/extend):
type GoogleAppsCardV1Chip struct {
	AltText string `json:"altText,omitempty\"` // The alternative text that's used for accessibility. Set descriptive text that lets users know what the chip does. For example, if a chip opens a hyperlink, write: "Opens a new browser tab and navigates to the Google Chat developer documentation at https://developers.google.com/workspace/chat".

	Disabled bool `json:"disabled,omitempty\"` // Whether the chip is in an inactive state and ignores user actions. Defaults to `false`.

	Enabled bool `json:"enabled,omitempty\"` // Deprecated: Use `disabled` instead. Whether the chip is in an active state and responds to user actions.

	Icon GoogleAppsCardV1Icon `json:"icon,omitempty\"` // The icon image. If both `icon` and `label` are set, then the icon appears before the label.

	Label string `json:"label,omitempty\"` // The text displayed inside the chip.

	OnClick GoogleAppsCardV1OnClick `json:"onClick,omitempty\"` // Optional. The action to perform when a user clicks the chip, such as opening a hyperlink or running a custom function.

}

// A list of chips layed out horizontally, which can either scroll horizontally or wrap to the next line. [Google Workspace add-ons and Chat apps](https://developers.google.com/workspace/extend):
type GoogleAppsCardV1ChipList struct {
	Chips []GoogleAppsCardV1Chip `json:"chips,omitempty\"` // An array of chips.

	Layout string `json:"layout,omitempty\"` // Specified chip list layout.

}

// Represent an expand and collapse control. [Google Workspace add-ons and Chat apps](https://developers.google.com/workspace/extend):
type GoogleAppsCardV1CollapseControl struct {
	CollapseButton GoogleAppsCardV1Button `json:"collapseButton,omitempty\"` // Optional. Define a customizable button to collapse the section. Both expand_button and collapse_button field must be set. Only one field set will not take into effect. If this field isn't set, the default button is used.

	ExpandButton GoogleAppsCardV1Button `json:"expandButton,omitempty\"` // Optional. Define a customizable button to expand the section. Both expand_button and collapse_button field must be set. Only one field set will not take into effect. If this field isn't set, the default button is used.

	HorizontalAlignment string `json:"horizontalAlignment,omitempty\"` // The horizontal alignment of the expand and collapse button.

}

// A column. [Google Workspace add-ons and Chat apps](https://developers.google.com/workspace/extend)
type GoogleAppsCardV1Column struct {
	HorizontalAlignment string `json:"horizontalAlignment,omitempty\"` // Specifies whether widgets align to the left, right, or center of a column.

	HorizontalSizeStyle string `json:"horizontalSizeStyle,omitempty\"` // Specifies how a column fills the width of the card.

	VerticalAlignment string `json:"verticalAlignment,omitempty\"` // Specifies whether widgets align to the top, bottom, or center of a column.

	Widgets []GoogleAppsCardV1Widgets `json:"widgets,omitempty\"` // An array of widgets included in a column. Widgets appear in the order that they are specified.

}

// The `Columns` widget displays up to 2 columns in a card or dialog. You can add widgets to each column; the widgets appear in the order that they are specified. For an example in Google Chat apps, see [Display cards and dialogs in columns](https://developers.google.com/workspace/chat/format-structure-card-dialog#display_cards_and_dialogs_in_columns). The height of each column is determined by the taller column. For example, if the first column is taller than the second column, both columns have the height of the first column. Because each column can contain a different number of widgets, you can't define rows or align widgets between the columns. Columns are displayed side-by-side. You can customize the width of each column using the `HorizontalSizeStyle` field. If the user's screen width is too narrow, the second column wraps below the first: * On web, the second column wraps if the screen width is less than or equal to 480 pixels. * On iOS devices, the second column wraps if the screen width is less than or equal to 300 pt. * On Android devices, the second column wraps if the screen width is less than or equal to 320 dp. To include more than two columns, or to use rows, use the `Grid` widget. [Google Workspace add-ons and Chat apps](https://developers.google.com/workspace/extend): The add-on UIs that support columns include: * The dialog displayed when users open the add-on from an email draft. * The dialog displayed when users open the add-on from the **Add attachment** menu in a Google Calendar event.
type GoogleAppsCardV1Columns struct {
	ColumnItems []GoogleAppsCardV1Column `json:"columnItems,omitempty\"` // An array of columns. You can include up to 2 columns in a card or dialog.

}

// Represents an action that is not specific to a widget. Available for Google Workspace add-ons that extend Google Workspace Studio. Unavailable for Google Chat apps.
type GoogleAppsCardV1CommonWidgetAction struct {
	UpdateVisibilityAction GoogleAppsCardV1UpdateVisibilityAction `json:"updateVisibilityAction,omitempty\"` // The action to update the visibility of a widget.

}

// Represents a condition that can be used to trigger an action. Available for Google Workspace add-ons that extend Google Workspace Studio. Unavailable for Google Chat apps.
type GoogleAppsCardV1Condition struct {
	ActionRuleId string `json:"actionRuleId,omitempty\"` // The unique identifier of the ActionRule.

	ExpressionDataCondition GoogleAppsCardV1ExpressionDataCondition `json:"expressionDataCondition,omitempty\"` // The condition that is determined by the expression data.

}

// A configuration object that helps configure the data sources for a widget. Available for Google Chat apps and Google Workspace add-ons that extend Google Workspace Studio.
type GoogleAppsCardV1DataSourceConfig struct {
	MinCharactersTrigger int `json:"minCharactersTrigger,omitempty\"` // The minimum number of characters the user must enter before this data provider is triggered (i.e., before it starts returning results).

	PlatformDataSource GoogleAppsCardV1PlatformDataSource `json:"platformDataSource,omitempty\"` // The data is from a Google Workspace application.

	RemoteDataSource GoogleAppsCardV1Action `json:"remoteDataSource,omitempty\"` // The data is from a remote data provider.

}

// Lets users input a date, a time, or both a date and a time. Supports form submission validation. When `Action.all_widgets_are_required` is set to `true` or this widget is specified in `Action.required_widgets`, the submission action is blocked unless a value is selected. For an example in Google Chat apps, see [Let a user pick a date and time](https://developers.google.com/workspace/chat/design-interactive-card-dialog#let_a_user_pick_a_date_and_time). Users can input text or use the picker to select dates and times. If users input an invalid date or time, the picker shows an error that prompts users to input the information correctly. [Google Workspace add-ons and Chat apps](https://developers.google.com/workspace/extend):
type GoogleAppsCardV1DateTimePicker struct {
	HostAppDataSource HostAppDataSourceMarkup `json:"hostAppDataSource,omitempty\"` // A data source that's unique to a Google Workspace host application, such as Gmail emails, Google Calendar events, or Google Chat messages. Available for Google Workspace add-ons that extend Google Workspace Studio. Unavailable for Google Chat apps.

	Label string `json:"label,omitempty\"` // The text that prompts users to input a date, a time, or a date and time. For example, if users are scheduling an appointment, use a label such as `Appointment date` or `Appointment date and time`.

	Name string `json:"name,omitempty\"` // The name by which the `DateTimePicker` is identified in a form input event. For details about working with form inputs, see [Receive form data](https://developers.google.com/workspace/chat/read-form-data).

	OnChangeAction GoogleAppsCardV1Action `json:"onChangeAction,omitempty\"` // Triggered when the user clicks **Save** or **Clear** from the `DateTimePicker` interface.

	TimezoneOffsetDate int `json:"timezoneOffsetDate,omitempty\"` // The number representing the time zone offset from UTC, in minutes. If set, the `value_ms_epoch` is displayed in the specified time zone. If unset, the value defaults to the user's time zone setting. Note: This field is in minutes, whereas user interaction event payloads typically provide time zone offsets in milliseconds (divide by `60000` to convert).

	TypeValue string `json:"type,omitempty\"` // Whether the widget supports inputting a date, a time, or the date and time.

	ValueMsEpoch int64 `json:"valueMsEpoch,omitempty\"` // The default value displayed in the widget, in milliseconds since [Unix epoch time](https://en.wikipedia.org/wiki/Unix_time). Specify the value based on the type of picker (`DateTimePickerType`): * `DATE_AND_TIME`: a calendar date and time in UTC. For example, to represent January 1, 2023 at 12:00 PM UTC, use `1672574400000`. * `DATE_ONLY`: a calendar date at 00:00:00 UTC. For example, to represent January 1, 2023, use `1672531200000`. * `TIME_ONLY`: a time in UTC. For example, to represent 12:00 PM, use `43200000` (or `12 * 60 * 60 * 1000`).

}

// A widget that displays text with optional decorations such as a label above or below the text, an icon in front of the text, a selection widget, or a button after the text. For an example in Google Chat apps, see [Display text with decorative text](https://developers.google.com/workspace/chat/add-text-image-card-dialog#display_text_with_decorative_elements). [Google Workspace add-ons and Chat apps](https://developers.google.com/workspace/extend):
type GoogleAppsCardV1DecoratedText struct {
	BottomLabel string `json:"bottomLabel,omitempty\"` // The text that appears below `text`. Always wraps.

	BottomLabelText GoogleAppsCardV1TextParagraph `json:"bottomLabelText,omitempty\"` // `TextParagraph` equivalent of `bottom_label`. Always wraps. Allows for more complex formatting than `bottom_label`. [Google Chat apps](https://developers.google.com/workspace/chat):

	Button GoogleAppsCardV1Button `json:"button,omitempty\"` // A button that a user can click to trigger an action.

	ContentText GoogleAppsCardV1TextParagraph `json:"contentText,omitempty\"` // `TextParagraph` equivalent of `text`. Allows for more complex formatting than `text`. [Google Chat apps](https://developers.google.com/workspace/chat):

	EndIcon GoogleAppsCardV1Icon `json:"endIcon,omitempty\"` // An icon displayed after the text. Supports [built-in](https://developers.google.com/workspace/chat/format-messages#builtinicons) and [custom](https://developers.google.com/workspace/chat/format-messages#customicons) icons.

	Icon GoogleAppsCardV1Icon `json:"icon,omitempty\"` // Deprecated in favor of `startIcon`.

	OnClick GoogleAppsCardV1OnClick `json:"onClick,omitempty\"` // This action is triggered when users click anywhere on the `DecoratedText` widget (including `text`, `top_label`, `bottom_label`, and icons), except when clicking a separate interactive control (`button` or `switch_control`).

	StartIcon GoogleAppsCardV1Icon `json:"startIcon,omitempty\"` // The icon displayed in front of the text.

	StartIconVerticalAlignment string `json:"startIconVerticalAlignment,omitempty\"` // Optional. Vertical alignment of the start icon. If not set, the icon will be vertically centered. [Google Chat apps](https://developers.google.com/workspace/chat):

	SwitchControl GoogleAppsCardV1SwitchControl `json:"switchControl,omitempty\"` // A switch widget that a user can click to change its state and trigger an action.

	Text string `json:"text,omitempty\"` // Required. The primary text. Supports simple formatting. For more information about formatting text, see [Formatting text in Google Chat apps](https://developers.google.com/workspace/chat/format-messages#card-formatting) and [Formatting text in Google Workspace add-ons](https://developers.google.com/apps-script/add-ons/concepts/widgets#text_formatting).

	TopLabel string `json:"topLabel,omitempty\"` // The text that appears above `text`. Always truncates.

	TopLabelText GoogleAppsCardV1TextParagraph `json:"topLabelText,omitempty\"` // `TextParagraph` equivalent of `top_label`. Always truncates. Allows for more complex formatting than `top_label`. [Google Chat apps](https://developers.google.com/workspace/chat):

	WrapText bool `json:"wrapText,omitempty\"` // The wrap text setting. If `true`, the text wraps and displays on multiple lines. Otherwise, the text is truncated. Only applies to `text`, not `topLabel` and `bottomLabel`.

}

// Displays a divider between widgets as a horizontal line. For an example in Google Chat apps, see [Add a horizontal divider between widgets](https://developers.google.com/workspace/chat/format-structure-card-dialog#add_a_horizontal_divider_between_widgets). [Google Workspace add-ons and Chat apps](https://developers.google.com/workspace/extend): For example, the following JSON creates a divider: ``` "divider": {} ```
type GoogleAppsCardV1Divider struct {
}

// Represents an actionthat can be performed on an ui element. Available for Google Workspace add-ons that extend Google Workspace Studio. Unavailable for Google Chat apps.
type GoogleAppsCardV1EventAction struct {
	ActionRuleId string `json:"actionRuleId,omitempty\"` // The unique identifier of the ActionRule.

	CommonWidgetAction GoogleAppsCardV1CommonWidgetAction `json:"commonWidgetAction,omitempty\"` // Common widget action.

	PostEventTriggers []GoogleAppsCardV1Trigger `json:"postEventTriggers,omitempty\"` // The list of triggers that will be triggered after the EventAction is executed.

}

// Represents the data that is used to evaluate an expression. Available for Google Workspace add-ons that extend Google Workspace Studio. Unavailable for Google Chat apps.
type GoogleAppsCardV1ExpressionData struct {
	Conditions []GoogleAppsCardV1Condition `json:"conditions,omitempty\"` // The list of conditions that are determined by the expression evaluation result.

	EventActions []GoogleAppsCardV1EventAction `json:"eventActions,omitempty\"` // The list of actions that the ExpressionData can be used.

	Expression string `json:"expression,omitempty\"` // The uncompiled expression.

	Id string `json:"id,omitempty\"` // The unique identifier of the ExpressionData.

}

// Represents a condition that is evaluated using CEL. Available for Google Workspace add-ons that extend Google Workspace Studio. Unavailable for Google Chat apps.
type GoogleAppsCardV1ExpressionDataCondition struct {
	ConditionType string `json:"conditionType,omitempty\"` // The type of the condition.

}

// Displays a grid with a collection of items. Items can only include text or images. For responsive columns, or to include more than text or images, use `Columns`. For an example in Google Chat apps, see [Display a Grid with a collection of items](https://developers.google.com/workspace/chat/format-structure-card-dialog#display_a_grid_with_a_collection_of_items). A grid supports any number of columns and items. The number of rows is determined by items divided by columns. A grid with 10 items and 2 columns has 5 rows. A grid with 11 items and 2 columns has 6 rows. [Google Workspace add-ons and Chat apps](https://developers.google.com/workspace/extend): For example, the following JSON creates a 2 column grid with a single item: ``` "grid": { "title": "A fine collection of items", "columnCount": 2, "borderStyle": { "type": "STROKE", "cornerRadius": 4 }, "items": [ { "image": { "imageUri": "https://www.example.com/image.png", "cropStyle": { "type": "SQUARE" }, "borderStyle": { "type": "STROKE" } }, "title": "An item" } ], "onClick": { "openLink": { "url": "https://www.example.com" } } } ```
type GoogleAppsCardV1Grid struct {
	BorderStyle GoogleAppsCardV1BorderStyle `json:"borderStyle,omitempty\"` // The border style to apply to each grid item.

	ColumnCount int `json:"columnCount,omitempty\"` // The number of columns to display in the grid. A default value is used if this field isn't specified, and that default value is different depending on where the grid is shown (dialog versus companion).

	Items []GoogleAppsCardV1GridItem `json:"items,omitempty\"` // The items to display in the grid.

	OnClick GoogleAppsCardV1OnClick `json:"onClick,omitempty\"` // This callback is reused by each individual grid item, but with the item's identifier added to the callback's parameters (under the key `"grid_item_identifier"`).

	Title string `json:"title,omitempty\"` // The text that displays in the grid header.

}

// Represents an item in a grid layout. Items can contain text, an image, or both text and an image. [Google Workspace add-ons and Chat apps](https://developers.google.com/workspace/extend):
type GoogleAppsCardV1GridItem struct {
	Id string `json:"id,omitempty\"` // A user-specified identifier for this grid item. This identifier is returned in the parent grid's `onClick` callback parameters under the key `"grid_item_identifier"` (`CommonEventObject.parameters["grid_item_identifier"]`).

	Image GoogleAppsCardV1ImageComponent `json:"image,omitempty\"` // The image that displays in the grid item.

	Layout string `json:"layout,omitempty\"` // The layout to use for the grid item.

	Subtitle string `json:"subtitle,omitempty\"` // The grid item's subtitle.

	Title string `json:"title,omitempty\"` // The grid item's title.

}

// An icon displayed in a widget on a card. For an example in Google Chat apps, see [Add an icon](https://developers.google.com/workspace/chat/add-text-image-card-dialog#add_an_icon). Supports [built-in](https://developers.google.com/workspace/chat/format-messages#builtinicons) and [custom](https://developers.google.com/workspace/chat/format-messages#customicons) icons. [Google Workspace add-ons and Chat apps](https://developers.google.com/workspace/extend):
type GoogleAppsCardV1Icon struct {
	AltText string `json:"altText,omitempty\"` // Optional. A description of the icon used for accessibility. If unspecified, the default value `Button` is provided. As a best practice, you should set a helpful description for what the icon displays, and if applicable, what it does. For example, `A user's account portrait`, or `Opens a new browser tab and navigates to the Google Chat developer documentation at https://developers.google.com/workspace/chat`. If the icon is set in a `Button`, the `altText` appears as helper text when the user hovers over the button. However, if the button also sets `text`, the icon's `altText` is ignored.

	IconUrl string `json:"iconUrl,omitempty\"` // Display a custom icon hosted at an HTTPS URL. For example: ``` "iconUrl": "https://developers.google.com/workspace/chat/images/quickstart-app-avatar.png" ``` Supported file types include `.png` and `.jpg`.

	ImageType string `json:"imageType,omitempty\"` // The crop style applied to the image. In some cases, applying a `CIRCLE` crop causes the image to be drawn larger than a built-in icon.

	KnownIcon string `json:"knownIcon,omitempty\"` // Display one of the built-in icons provided by Google Workspace. For example, to display an airplane icon, specify `AIRPLANE`. For a bus, specify `BUS`. For a full list of supported icons, see [built-in icons](https://developers.google.com/workspace/chat/format-messages#builtinicons).

	MaterialIcon GoogleAppsCardV1MaterialIcon `json:"materialIcon,omitempty\"` // Display one of the [Google Material Icons](https://fonts.google.com/icons). For example, to display a [checkbox icon](https://fonts.google.com/icons?selected=Material%20Symbols%20Outlined%3Acheck_box%3AFILL%400%3Bwght%40400%3BGRAD%400%3Bopsz%4048), use ``` "materialIcon": { "name": "check_box" } ``` [Google Chat apps](https://developers.google.com/workspace/chat):

}

// An image that is specified by a URL and can have an `onClick` action. For an example, see [Add an image](https://developers.google.com/workspace/chat/add-text-image-card-dialog#add_an_image). [Google Workspace add-ons and Chat apps](https://developers.google.com/workspace/extend):
type GoogleAppsCardV1Image struct {
	AltText string `json:"altText,omitempty\"` // The alternative text of this image that's used for accessibility.

	ImageUrl string `json:"imageUrl,omitempty\"` // The HTTPS URL that hosts the image. For example: ``` https://developers.google.com/workspace/chat/images/quickstart-app-avatar.png ```

	OnClick GoogleAppsCardV1OnClick `json:"onClick,omitempty\"` // When a user clicks the image, the click triggers this action.

}

// Represents an image. [Google Workspace add-ons and Chat apps](https://developers.google.com/workspace/extend):
type GoogleAppsCardV1ImageComponent struct {
	AltText string `json:"altText,omitempty\"` // The accessibility label for the image.

	BorderStyle GoogleAppsCardV1BorderStyle `json:"borderStyle,omitempty\"` // The border style to apply to the image.

	CropStyle GoogleAppsCardV1ImageCropStyle `json:"cropStyle,omitempty\"` // The crop style to apply to the image.

	ImageUri string `json:"imageUri,omitempty\"` // The image URL.

}

// Represents the crop style applied to an image. [Google Workspace add-ons and Chat apps](https://developers.google.com/workspace/extend): For example, here's how to apply a 16:9 aspect ratio: ``` cropStyle { "type": "RECTANGLE_CUSTOM", "aspectRatio": 16/9 } ```
type GoogleAppsCardV1ImageCropStyle struct {
	AspectRatio float64 `json:"aspectRatio,omitempty\"` // The aspect ratio to use if the crop type is `RECTANGLE_CUSTOM`. For example, here's how to apply a 16:9 aspect ratio: ``` cropStyle { "type": "RECTANGLE_CUSTOM", "aspectRatio": 16/9 } ```

	TypeValue string `json:"type,omitempty\"` // The crop type.

}

// A [Google Material Icon](https://fonts.google.com/icons), which includes over 2500+ options. For example, to display a [checkbox icon](https://fonts.google.com/icons?selected=Material%20Symbols%20Outlined%3Acheck_box%3AFILL%400%3Bwght%40400%3BGRAD%400%3Bopsz%4048) with customized weight and grade, write the following: ``` { "name": "check_box", "fill": true, "weight": 300, "grade": -25 } ``` [Google Chat apps](https://developers.google.com/workspace/chat):
type GoogleAppsCardV1MaterialIcon struct {
	Fill bool `json:"fill,omitempty\"` // Whether the icon renders as filled. Default value is false. To preview different icon settings, go to [Google Font Icons](https://fonts.google.com/icons) and adjust the settings under **Customize**.

	Grade int `json:"grade,omitempty\"` // Weight and grade affect a symbol’s thickness. Adjustments to grade are more granular than adjustments to weight and have a small impact on the size of the symbol. Choose from {-25, 0, 200}. If absent, default value is 0. If any other value is specified, the default value is used. To preview different icon settings, go to [Google Font Icons](https://fonts.google.com/icons) and adjust the settings under **Customize**.

	Name string `json:"name,omitempty\"` // The icon name defined in the [Google Material Icon](https://fonts.google.com/icons), for example, `check_box`. Any invalid names are abandoned and replaced with empty string and results in the icon failing to render.

	Weight int `json:"weight,omitempty\"` // The stroke weight of the icon. Choose from {100, 200, 300, 400, 500, 600, 700}. If absent, default value is 400. If any other value is specified, the default value is used. To preview different icon settings, go to [Google Font Icons](https://fonts.google.com/icons) and adjust the settings under **Customize**.

}

// A list of widgets that can be displayed in a containing layout, such as a `CarouselCard`. [Google Chat apps](https://developers.google.com/workspace/chat):
type GoogleAppsCardV1NestedWidget struct {
	ButtonList GoogleAppsCardV1ButtonList `json:"buttonList,omitempty\"` // A button list widget.

	Image GoogleAppsCardV1Image `json:"image,omitempty\"` // An image widget.

	TextParagraph GoogleAppsCardV1TextParagraph `json:"textParagraph,omitempty\"` // A text paragraph widget.

}

// Represents how to respond when users click an interactive element on a card, such as a button. [Google Workspace add-ons and Chat apps](https://developers.google.com/workspace/extend):
type GoogleAppsCardV1OnClick struct {
	Action GoogleAppsCardV1Action `json:"action,omitempty\"` // If specified, an action is triggered by this `onClick`.

	Card GoogleAppsCardV1Card `json:"card,omitempty\"` // A new card is pushed to the card stack after clicking if specified. [Google Workspace add-ons](https://developers.google.com/workspace/add-ons):

	OpenDynamicLinkAction GoogleAppsCardV1Action `json:"openDynamicLinkAction,omitempty\"` // An add-on triggers this action when the action needs to open a link. This differs from the `open_link` above in that this needs to talk to server to get the link. Thus some preparation work is required for web client to do before the open link action response comes back. [Google Workspace add-ons](https://developers.google.com/workspace/add-ons):

	OpenLink GoogleAppsCardV1OpenLink `json:"openLink,omitempty\"` // If specified, this `onClick` triggers an open link action.

	OverflowMenu GoogleAppsCardV1OverflowMenu `json:"overflowMenu,omitempty\"` // If specified, this `onClick` opens an overflow menu.

}

// Represents an `onClick` event that opens a hyperlink. [Google Workspace add-ons and Chat apps](https://developers.google.com/workspace/extend):
type GoogleAppsCardV1OpenLink struct {
	OnClose string `json:"onClose,omitempty\"` // Whether the client forgets about a link after opening it, or observes it until the window closes. [Google Workspace add-ons](https://developers.google.com/workspace/add-ons):

	OpenAs string `json:"openAs,omitempty\"` // How to open a link. [Google Workspace add-ons](https://developers.google.com/workspace/add-ons):

	Url string `json:"url,omitempty\"` // The URL to open. HTTP URLs are converted to HTTPS.

}

// A widget that presents a pop-up menu with one or more actions that users can invoke. For example, showing non-primary actions in a card. You can use this widget when actions don't fit in the available space. To use, specify this widget in the `OnClick` action of widgets that support it. For example, in a `Button`. [Google Workspace add-ons and Chat apps](https://developers.google.com/workspace/extend):
type GoogleAppsCardV1OverflowMenu struct {
	Items []GoogleAppsCardV1OverflowMenuItem `json:"items,omitempty\"` // Required. The list of menu options.

}

// An option that users can invoke in an overflow menu. [Google Workspace add-ons and Chat apps](https://developers.google.com/workspace/extend):
type GoogleAppsCardV1OverflowMenuItem struct {
	Disabled bool `json:"disabled,omitempty\"` // Whether the menu option is disabled. Defaults to false.

	OnClick GoogleAppsCardV1OnClick `json:"onClick,omitempty\"` // Required. The action invoked when a menu option is selected. This `OnClick` cannot contain an `OverflowMenu`, any specified `OverflowMenu` is dropped and the menu item disabled.

	StartIcon GoogleAppsCardV1Icon `json:"startIcon,omitempty\"` // The icon displayed in front of the text.

	Text string `json:"text,omitempty\"` // Required. The text that identifies or describes the item to users.

}

// For a `SelectionInput` widget that uses a multiselect menu, a data source from Google Workspace. Used to populate items in a multiselect menu. [Google Chat apps](https://developers.google.com/workspace/chat):
type GoogleAppsCardV1PlatformDataSource struct {
	CommonDataSource string `json:"commonDataSource,omitempty\"` // A data source shared by all Google Workspace applications, such as users in a Google Workspace organization.

	HostAppDataSource HostAppDataSourceMarkup `json:"hostAppDataSource,omitempty\"` // A data source that's unique to a Google Workspace host application, such spaces in Google Chat. This field supports the Google API Client Libraries but isn't available in the Cloud Client Libraries. To learn more, see [Install the client libraries](https://developers.google.com/workspace/chat/libraries).

}

// A section contains a collection of widgets that are rendered vertically in the order that they're specified. [Google Workspace add-ons and Chat apps](https://developers.google.com/workspace/extend):
type GoogleAppsCardV1Section struct {
	CollapseControl GoogleAppsCardV1CollapseControl `json:"collapseControl,omitempty\"` // Optional. Define the expand and collapse button of the section. This button will be shown only if the section is collapsible. If this field isn't set, the default button is used.

	Collapsible bool `json:"collapsible,omitempty\"` // Indicates whether this section is collapsible. Collapsible sections hide some or all widgets, but users can expand the section to reveal the hidden widgets by clicking **Show more**. Users can hide the widgets again by clicking **Show less**. To determine which widgets are hidden, specify `uncollapsibleWidgetsCount`.

	Header string `json:"header,omitempty\"` // Text that appears at the top of a section. Supports simple HTML formatted text. For more information about formatting text, see [Formatting text in Google Chat apps](https://developers.google.com/workspace/chat/format-messages#card-formatting) and [Formatting text in Google Workspace add-ons](https://developers.google.com/apps-script/add-ons/concepts/widgets#text_formatting).

	Id string `json:"id,omitempty\"` // A unique ID assigned to the section that's used to identify the section to be mutated. The ID has a character limit of 64 characters and should be in the format of `[a-zA-Z0-9-]+`. Available for Google Workspace add-ons that extend Google Workspace Studio. Unavailable for Google Chat apps.

	UncollapsibleWidgetsCount int `json:"uncollapsibleWidgetsCount,omitempty\"` // The number of uncollapsible widgets which remain visible even when a section is collapsed. For example, when a section contains five widgets and the `uncollapsibleWidgetsCount` is set to `2`, the first two widgets are always shown and the last three are collapsed by default. The `uncollapsibleWidgetsCount` is taken into account only when `collapsible` is `true`.

	Widgets []GoogleAppsCardV1Widget `json:"widgets,omitempty\"` // All the widgets in the section. Must contain at least one widget. A card supports up to 100 widgets across all sections.

}

// A widget that creates one or more UI items that users can select. Supports form submission validation for `dropdown` and `multiselect` menus only. When `Action.all_widgets_are_required` is set to `true` or this widget is specified in `Action.required_widgets`, the submission action is blocked unless a value is selected. For example, a dropdown menu or checkboxes. You can use this widget to collect data that can be predicted or enumerated. For an example in Google Chat apps, see [Add selectable UI elements](/workspace/chat/design-interactive-card-dialog#add_selectable_ui_elements). Chat apps can process the value of items that users select or input. For details about working with form inputs, see [Receive form data](https://developers.google.com/workspace/chat/read-form-data). To collect undefined or abstract data from users, use the TextInput widget. [Google Workspace add-ons and Chat apps](https://developers.google.com/workspace/extend):
type GoogleAppsCardV1SelectionInput struct {
	DataSourceConfigs []GoogleAppsCardV1DataSourceConfig `json:"dataSourceConfigs,omitempty\"` // Optional. The data source configs for the selection control. This field provides more fine-grained control over the data source. If specified, the `multi_select_max_selected_items` field, `multi_select_min_query_length` field, `external_data_source` field and `platform_data_source` field are ignored. Available for Google Workspace add-ons that extend Google Workspace Studio. Available for the `Dropdown widget` in Google Chat apps. For the `Dropdown` widget in Google Chat apps, only one `DataSourceConfig` is supported. If multiple `DataSourceConfig`s are set, only the first one is used.

	ExternalDataSource GoogleAppsCardV1Action `json:"externalDataSource,omitempty\"` // An external data source, such as a relational database. When users type in the widget, the query string is passed to this action in `CommonEventObject.parameters["autocomplete_widget_query"]`.

	HintText string `json:"hintText,omitempty\"` // Optional. Text that appears below the selection input field meant to assist users by prompting them to enter a certain value. This text is always visible. Available for Google Workspace add-ons that extend Google Workspace Studio. Unavailable for Google Chat apps.

	Items []GoogleAppsCardV1SelectionItem `json:"items,omitempty\"` // An array of selectable items. For example, an array of radio buttons or checkboxes. Supports up to 100 items.

	Label string `json:"label,omitempty\"` // The text that appears above the selection input field in the user interface. Specify text that helps the user enter the information your app needs. For example, if users are selecting the urgency of a work ticket from a drop-down menu, the label might be "Urgency" or "Select urgency".

	MultiSelectMaxSelectedItems int `json:"multiSelectMaxSelectedItems,omitempty\"` // For multiselect menus, the maximum number of items that a user can select. Minimum value is 1 item. If unspecified, defaults to 3 items.

	MultiSelectMinQueryLength int `json:"multiSelectMinQueryLength,omitempty\"` // For multiselect menus, the number of text characters that a user inputs before the menu returns suggested selection items. If unset, the multiselect menu uses the following default values: * If the menu uses a static array of `SelectionInput` items, defaults to 0 characters and immediately populates items from the array. * If the menu uses a dynamic data source (`multi_select_data_source`), defaults to 3 characters before querying the data source to return suggested items.

	Name string `json:"name,omitempty\"` // Required. The name that identifies the selection input in a form input event. For details about working with form inputs, see [Receive form data](https://developers.google.com/workspace/chat/read-form-data).

	OnChangeAction GoogleAppsCardV1Action `json:"onChangeAction,omitempty\"` // If specified, the form is submitted when the selection changes. If not specified, you must specify a separate button that submits the form. For details about working with form inputs, see [Receive form data](https://developers.google.com/workspace/chat/read-form-data).

	PlatformDataSource GoogleAppsCardV1PlatformDataSource `json:"platformDataSource,omitempty\"` // A data source from Google Workspace.

	TypeValue string `json:"type,omitempty\"` // The type of items that are displayed to users in a `SelectionInput` widget. Selection types support different types of interactions. For example, users can select one or more checkboxes, but they can only select one value from a dropdown menu.

}

// An item that users can select in a selection input, such as a checkbox or switch. Supports up to 100 items. [Google Workspace add-ons and Chat apps](https://developers.google.com/workspace/extend):
type GoogleAppsCardV1SelectionItem struct {
	BottomText string `json:"bottomText,omitempty\"` // For multiselect menus, a text description or label that's displayed below the item's `text` field.

	Selected bool `json:"selected,omitempty\"` // Whether the item is selected by default. If the selection input only accepts one value (such as for radio buttons or a dropdown menu), only set this field for one item.

	StartIconUri string `json:"startIconUri,omitempty\"`

	Text string `json:"text,omitempty\"` // The text that identifies or describes the item to users.

	Value string `json:"value,omitempty\"` // The value associated with this item. The client should use this as a form input value. For details about working with form inputs, see [Receive form data](https://developers.google.com/workspace/chat/read-form-data).

}

// One suggested value that users can enter in a text input field. [Google Workspace add-ons and Chat apps](https://developers.google.com/workspace/extend):
type GoogleAppsCardV1SuggestionItem struct {
	Text string `json:"text,omitempty\"` // The value of a suggested input to a text input field. This is equivalent to what users enter themselves.

}

// Suggested values that users can enter. These values appear when users click inside the text input field. As users type, the suggested values dynamically filter to match what the users have typed. For example, a text input field for programming language might suggest Java, JavaScript, Python, and C++. When users start typing `Jav`, the list of suggestions filters to show `Java` and `JavaScript`. Suggested values help guide users to enter values that your app can make sense of. When referring to JavaScript, some users might enter `javascript` and others `java script`. Suggesting `JavaScript` can standardize how users interact with your app. When specified, `TextInput.type` is always `SINGLE_LINE`, even if it's set to `MULTIPLE_LINE`. [Google Workspace add-ons and Chat apps](https://developers.google.com/workspace/extend):
type GoogleAppsCardV1Suggestions struct {
	Items []GoogleAppsCardV1SuggestionItem `json:"items,omitempty\"` // A list of suggestions used for autocomplete recommendations in text input fields.

}

// Either a toggle-style switch or a checkbox inside a `decoratedText` widget. [Google Workspace add-ons and Chat apps](https://developers.google.com/workspace/extend): Only supported in the `decoratedText` widget.
type GoogleAppsCardV1SwitchControl struct {
	ControlType string `json:"controlType,omitempty\"` // How the switch appears in the user interface. [Google Workspace add-ons and Chat apps](https://developers.google.com/workspace/extend):

	Name string `json:"name,omitempty\"` // The name by which the switch widget is identified in a form input event (as the key in `CommonEventObject.form_inputs`). For details about working with form inputs, see [Receive form data](https://developers.google.com/workspace/chat/read-form-data).

	OnChangeAction GoogleAppsCardV1Action `json:"onChangeAction,omitempty\"` // The action to perform when the switch state is changed, such as what function to run.

	Selected bool `json:"selected,omitempty\"` // When `true`, the switch is selected, and its `value` is included in `CommonEventObject.form_inputs[name].string_inputs.value`.

	Value string `json:"value,omitempty\"` // The value returned in `CommonEventObject.form_inputs[name].string_inputs` when the switch is selected (`selected` is `true`). If `selected` is `true` and `value` is unset, an empty string (`""`) is returned in `string_inputs.value`. When `selected` is `false`, this value is omitted from `string_inputs.value`. For details about working with form inputs, see [Receive form data](https://developers.google.com/workspace/chat/read-form-data).

}

// A field in which users can enter text. Supports suggestions and on-change actions. Supports form submission validation. When `Action.all_widgets_are_required` is set to `true` or this widget is specified in `Action.required_widgets`, the submission action is blocked unless a value is entered. For an example in Google Chat apps, see [Add a field in which a user can enter text](https://developers.google.com/workspace/chat/design-interactive-card-dialog#add_a_field_in_which_a_user_can_enter_text). Chat apps receive and can process the value of entered text during form input events. For details about working with form inputs, see [Receive form data](https://developers.google.com/workspace/chat/read-form-data). When you need to collect undefined or abstract data from users, use a text input. To collect defined or enumerated data from users, use the SelectionInput widget. [Google Workspace add-ons and Chat apps](https://developers.google.com/workspace/extend):
type GoogleAppsCardV1TextInput struct {
	AutoCompleteAction GoogleAppsCardV1Action `json:"autoCompleteAction,omitempty\"` // Optional. Specify what action to take when the text input field provides suggestions to users who interact with it. If unspecified, the suggestions are set by `initialSuggestions` and are processed by the client. If specified, the app takes the action specified here, such as running a custom function. [Google Workspace add-ons](https://developers.google.com/workspace/add-ons):

	HintText string `json:"hintText,omitempty\"` // Text that appears below the text input field meant to assist users by prompting them to enter a certain value. This text is always visible. Required if `label` is unspecified. Otherwise, optional.

	HostAppDataSource HostAppDataSourceMarkup `json:"hostAppDataSource,omitempty\"` // A data source that's unique to a Google Workspace host application, such as Gmail emails, Google Calendar events, or Google Chat messages. Available for Google Workspace add-ons that extend Google Workspace Studio. Unavailable for Google Chat apps.

	InitialSuggestions GoogleAppsCardV1Suggestions `json:"initialSuggestions,omitempty\"` // Suggested values that users can enter. These values appear when users click inside the text input field. As users type, the suggested values dynamically filter to match what the users have typed. For example, a text input field for programming language might suggest Java, JavaScript, Python, and C++. When users start typing `Jav`, the list of suggestions filters to show just `Java` and `JavaScript`. Suggested values help guide users to enter values that your app can make sense of. When referring to JavaScript, some users might enter `javascript` and others `java script`. Suggesting `JavaScript` can standardize how users interact with your app. When specified, `TextInput.type` is always `SINGLE_LINE`, even if it's set to `MULTIPLE_LINE`. [Google Workspace add-ons and Chat apps](https://developers.google.com/workspace/extend):

	Label string `json:"label,omitempty\"` // The text that appears above the text input field in the user interface. Specify text that helps the user enter the information your app needs. For example, if you are asking someone's name, but specifically need their surname, write `surname` instead of `name`. Required if `hintText` is unspecified. Otherwise, optional.

	Name string `json:"name,omitempty\"` // The name by which the text input is identified in a form input event. For details about working with form inputs, see [Receive form data](https://developers.google.com/workspace/chat/read-form-data).

	OnChangeAction GoogleAppsCardV1Action `json:"onChangeAction,omitempty\"` // What to do when a change occurs in the text input field. For example, a user adding to the field or deleting text. Examples of actions to take include running a custom function or opening a [dialog](https://developers.google.com/workspace/chat/dialogs) in Google Chat.

	PlaceholderText string `json:"placeholderText,omitempty\"` // Text that appears in the text input field when the field is empty. Use this text to prompt users to enter a value. For example, `Enter a number from 0 to 100`. [Google Chat apps](https://developers.google.com/workspace/chat):

	TypeValue string `json:"type,omitempty\"` // How a text input field appears in the user interface. For example, whether the field is single or multi-line.

	Validation GoogleAppsCardV1Validation `json:"validation,omitempty\"` // Specify the input format validation necessary for this text field. [Google Workspace add-ons and Chat apps](https://developers.google.com/workspace/extend):

	Value string `json:"value,omitempty\"` // The value entered by a user, returned as part of a form input event. For details about working with form inputs, see [Receive form data](https://developers.google.com/workspace/chat/read-form-data).

}

// A paragraph of text that supports formatting. For an example in Google Chat apps, see [Add a paragraph of formatted text](https://developers.google.com/workspace/chat/add-text-image-card-dialog#add_a_paragraph_of_formatted_text). For more information about formatting text, see [Formatting text in Google Chat apps](https://developers.google.com/workspace/chat/format-messages#card-formatting) and [Formatting text in Google Workspace add-ons](https://developers.google.com/apps-script/add-ons/concepts/widgets#text_formatting). [Google Workspace add-ons and Chat apps](https://developers.google.com/workspace/extend):
type GoogleAppsCardV1TextParagraph struct {
	MaxLines int `json:"maxLines,omitempty\"` // The maximum number of lines of text that are displayed in the widget. If the text exceeds the specified maximum number of lines, the excess content is concealed behind a **show more** button. If the text is equal or shorter than the specified maximum number of lines, a **show more** button isn't displayed. The default value is 0, in which case all context is displayed. Negative values are ignored.

	Text string `json:"text,omitempty\"` // The text that's shown in the widget.

	TextSyntax string `json:"textSyntax,omitempty\"` // The syntax of the text. If not set, the text is rendered as HTML. [Google Chat apps](https://developers.google.com/workspace/chat):

}

// Represents a trigger. Available for Google Workspace add-ons that extend Google Workspace Studio. Unavailable for Google Chat apps.
type GoogleAppsCardV1Trigger struct {
	ActionRuleId string `json:"actionRuleId,omitempty\"` // The unique identifier of the ActionRule.

}

// Represents an action that updates the visibility of a widget. Available for Google Workspace add-ons that extend Google Workspace Studio. Unavailable for Google Chat apps.
type GoogleAppsCardV1UpdateVisibilityAction struct {
	Visibility string `json:"visibility,omitempty\"` // The new visibility.

}

// Represents the necessary data for validating the widget it's attached to. [Google Workspace add-ons and Chat apps](https://developers.google.com/workspace/extend):
type GoogleAppsCardV1Validation struct {
	CharacterLimit int `json:"characterLimit,omitempty\"` // Specify the character limit for text input widgets. Note that this is only used for text input and is ignored for other widgets. [Google Workspace add-ons and Chat apps](https://developers.google.com/workspace/extend):

	InputType string `json:"inputType,omitempty\"` // Specify the type of the input widgets. [Google Workspace add-ons and Chat apps](https://developers.google.com/workspace/extend):

}

// Each card is made up of widgets. A widget is a composite object that can represent one of text, images, buttons, and other object types.
type GoogleAppsCardV1Widget struct {
	ButtonList GoogleAppsCardV1ButtonList `json:"buttonList,omitempty\"` // A list of buttons. For example, the following JSON creates two buttons. The first is a blue text button and the second is an image button that opens a link: ``` "buttonList": { "buttons": [ { "text": "Edit", "color": { "red": 0, "green": 0, "blue": 1 }, "disabled": true }, { "icon": { "knownIcon": "INVITE", "altText": "check calendar" }, "onClick": { "openLink": { "url": "https://example.com/calendar" } } } ] } ```

	Carousel GoogleAppsCardV1Carousel `json:"carousel,omitempty\"` // Contains a collection of `CarouselCard` items, each of which contains nested widgets. For example, this is a JSON representation of a carousel that contains two carousel cards, each with a text paragraph: ``` { "carouselCards": [ { "widgets": [ { "textParagraph": { "text": "First text paragraph in the carousel." } } ] }, { "widgets": [ { "textParagraph": { "text": "Second text paragraph in the carousel." } } ] } ] } ```

	ChipList GoogleAppsCardV1ChipList `json:"chipList,omitempty\"` // A list of chips. For example, the following JSON creates two chips. The first is a text chip and the second is an icon chip that opens a link: ``` "chipList": { "chips": [ { "label": "Edit", "disabled": true }, { "icon": { "knownIcon": "INVITE", "altText": "check calendar" }, "onClick": { "openLink": { "url": "https://example.com/calendar" } } } ] } ```

	Columns GoogleAppsCardV1Columns `json:"columns,omitempty\"` // Displays up to 2 columns. To include more than 2 columns, or to use rows, use the `Grid` widget. For example, the following JSON creates 2 columns that each contain text paragraphs: ``` "columns": { "columnItems": [ { "horizontalSizeStyle": "FILL_AVAILABLE_SPACE", "horizontalAlignment": "CENTER", "verticalAlignment": "CENTER", "widgets": [ { "textParagraph": { "text": "First column text paragraph" } } ] }, { "horizontalSizeStyle": "FILL_AVAILABLE_SPACE", "horizontalAlignment": "CENTER", "verticalAlignment": "CENTER", "widgets": [ { "textParagraph": { "text": "Second column text paragraph" } } ] } ] } ```

	DateTimePicker GoogleAppsCardV1DateTimePicker `json:"dateTimePicker,omitempty\"` // Displays a widget that lets users input a date, time, or date and time. For example, the following JSON creates a date time picker to schedule an appointment: ``` "dateTimePicker": { "name": "appointment_time", "label": "Book your appointment at:", "type": "DATE_AND_TIME", "valueMsEpoch": 796435200000 } ```

	DecoratedText GoogleAppsCardV1DecoratedText `json:"decoratedText,omitempty\"` // Displays a decorated text item. For example, the following JSON creates a decorated text widget showing email address: ``` "decoratedText": { "startIcon": { "knownIcon": "EMAIL" }, "topLabel": "Email Address", "text": "sasha@example.com", "bottomLabel": "This is a new Email address!", "switchControl": { "name": "has_send_welcome_email_to_sasha", "selected": false, "controlType": "CHECK_BOX" } } ```

	Divider GoogleAppsCardV1Divider `json:"divider,omitempty\"` // Displays a horizontal line divider between widgets. For example, the following JSON creates a divider: ``` "divider": { } ```

	EventActions []GoogleAppsCardV1EventAction `json:"eventActions,omitempty\"` // Specifies the event actions that can be performed on the widget. Available for Google Workspace add-ons that extend Google Workspace Studio. Unavailable for Google Chat apps.

	Grid GoogleAppsCardV1Grid `json:"grid,omitempty\"` // Displays a grid with a collection of items. A grid supports any number of columns and items. The number of rows is determined by the upper bounds of the number items divided by the number of columns. A grid with 10 items and 2 columns has 5 rows. A grid with 11 items and 2 columns has 6 rows. [Google Workspace add-ons and Chat apps](https://developers.google.com/workspace/extend): For example, the following JSON creates a 2 column grid with a single item: ``` "grid": { "title": "A fine collection of items", "columnCount": 2, "borderStyle": { "type": "STROKE", "cornerRadius": 4 }, "items": [ { "image": { "imageUri": "https://www.example.com/image.png", "cropStyle": { "type": "SQUARE" }, "borderStyle": { "type": "STROKE" } }, "title": "An item" } ], "onClick": { "openLink": { "url": "https://www.example.com" } } } ```

	HorizontalAlignment string `json:"horizontalAlignment,omitempty\"` // Specifies whether widgets align to the left, right, or center of a column.

	Id string `json:"id,omitempty\"` // A unique ID assigned to the widget that's used to identify the widget to be mutated. The ID has a character limit of 64 characters and should be in the format of `[a-zA-Z0-9-]+`. Available for Google Workspace add-ons that extend Google Workspace Studio. Unavailable for Google Chat apps.

	Image GoogleAppsCardV1Image `json:"image,omitempty\"` // Displays an image. For example, the following JSON creates an image with alternative text: ``` "image": { "imageUrl": "https://developers.google.com/workspace/chat/images/quickstart-app-avatar.png", "altText": "Chat app avatar" } ```

	SelectionInput GoogleAppsCardV1SelectionInput `json:"selectionInput,omitempty\"` // Displays a selection control that lets users select items. Selection controls can be checkboxes, radio buttons, switches, or dropdown menus. For example, the following JSON creates a dropdown menu that lets users choose a size: ``` "selectionInput": { "name": "size", "label": "Size", "type": "DROPDOWN", "items": [ { "text": "S", "value": "small", "selected": false }, { "text": "M", "value": "medium", "selected": true }, { "text": "L", "value": "large", "selected": false }, { "text": "XL", "value": "extra_large", "selected": false } ] } ```

	TextInput GoogleAppsCardV1TextInput `json:"textInput,omitempty\"` // Displays a text box that users can type into. For example, the following JSON creates a text input for an email address: ``` "textInput": { "name": "mailing_address", "label": "Mailing Address" } ``` As another example, the following JSON creates a text input for a programming language with static suggestions: ``` "textInput": { "name": "preferred_programing_language", "label": "Preferred Language", "initialSuggestions": { "items": [ { "text": "C++" }, { "text": "Java" }, { "text": "JavaScript" }, { "text": "Python" } ] } } ```

	TextParagraph GoogleAppsCardV1TextParagraph `json:"textParagraph,omitempty\"` // Displays a text paragraph. Supports simple HTML formatted text. For more information about formatting text, see [Formatting text in Google Chat apps](https://developers.google.com/workspace/chat/format-messages#card-formatting) and [Formatting text in Google Workspace add-ons](https://developers.google.com/apps-script/add-ons/concepts/widgets#text_formatting). For example, the following JSON creates a bolded text: ``` "textParagraph": { "text": " *bold text*" } ```

	Visibility string `json:"visibility,omitempty\"` // Specifies whether the widget is visible or hidden. The default value is `VISIBLE`. Available for Google Workspace add-ons that extend Google Workspace Studio. Unavailable for Google Chat apps.

}

// The supported widgets that you can include in a column. [Google Workspace add-ons and Chat apps](https://developers.google.com/workspace/extend)
type GoogleAppsCardV1Widgets struct {
	ButtonList GoogleAppsCardV1ButtonList `json:"buttonList,omitempty\"` // ButtonList widget.

	ChipList GoogleAppsCardV1ChipList `json:"chipList,omitempty\"` // ChipList widget.

	DateTimePicker GoogleAppsCardV1DateTimePicker `json:"dateTimePicker,omitempty\"` // DateTimePicker widget.

	DecoratedText GoogleAppsCardV1DecoratedText `json:"decoratedText,omitempty\"` // DecoratedText widget.

	Image GoogleAppsCardV1Image `json:"image,omitempty\"` // Image widget.

	SelectionInput GoogleAppsCardV1SelectionInput `json:"selectionInput,omitempty\"` // SelectionInput widget.

	TextInput GoogleAppsCardV1TextInput `json:"textInput,omitempty\"` // TextInput widget.

	TextParagraph GoogleAppsCardV1TextParagraph `json:"textParagraph,omitempty\"` // TextParagraph widget.

}

// An icon displayed in a prompt or thread.
type GoogleChatV1Icon struct {
	AltText string `json:"altText,omitempty\"` // Optional. The alternative text of this icon that's used for accessibility.

	MaterialIcon GoogleAppsCardV1MaterialIcon `json:"materialIcon,omitempty\"` // Displays one of the [Google Material Icons](https://fonts.google.com/icons). For example, to display a [checkbox icon](https://fonts.google.com/icons?selected=Material%20Symbols%20Outlined%3Acheck_box%3AFILL%400%3Bwght%40400%3BGRAD%400%3Bopsz%4048), use ``` "material_icon": { "name": "check_box" } ```

}

// Represents a [section](https://support.google.com/chat/answer/16059854) in Google Chat. Sections help users organize their spaces. There are two types of sections: 1. **System Sections:** These are predefined sections managed by Google Chat. Their resource names are fixed, and they cannot be created, deleted, or have their `display_name` modified. Examples include: * `users/{user}/sections/default-direct-messages` * `users/{user}/sections/default-spaces` * `users/{user}/sections/default-apps` 2. **Custom Sections:** These are sections created and managed by the user. Creating a custom section using `CreateSection` **requires** a `display_name`. Custom sections can be updated using `UpdateSection` and deleted using `DeleteSection`.
type GoogleChatV1Section struct {
	DisplayName string `json:"displayName,omitempty\"` // Optional. The section's display name. Only populated for sections of type `CUSTOM_SECTION`. Supports up to 80 characters. Required when creating a `CUSTOM_SECTION`.

	Name string `json:"name,omitempty\"` // Identifier. Resource name of the section. For system sections, the section ID is a constant string: - DEFAULT_DIRECT_MESSAGES: `users/{user}/sections/default-direct-messages` - DEFAULT_SPACES: `users/{user}/sections/default-spaces` - DEFAULT_APPS: `users/{user}/sections/default-apps` Format: `users/{user}/sections/{section}`

	SortOrder int `json:"sortOrder,omitempty\"` // Output only. The order of the section in relation to other sections. Sections with a lower `sort_order` value appear before sections with a higher value.

	TypeValue string `json:"type,omitempty\"` // Required. The type of the section.

}

// A Google Group in Google Chat.
type Group struct {
	Name string `json:"name,omitempty\"` // Resource name for a Google Group. Represents a [group](https://cloud.google.com/identity/docs/reference/rest/v1/groups) in Cloud Identity Groups API. Format: groups/{group}

}

// A data source from a Google Workspace application. The data source populates available items for a widget.
type HostAppDataSourceMarkup struct {
	ChatDataSource ChatClientDataSourceMarkup `json:"chatDataSource,omitempty\"` // A data source from Google Chat.

	WorkflowDataSource WorkflowDataSourceMarkup `json:"workflowDataSource,omitempty\"` // A data source from Google Workflow.

}

// An image that's specified by a URL and can have an `onclick` action.
type Image struct {
	AspectRatio float64 `json:"aspectRatio,omitempty\"` // The aspect ratio of this image (width and height). This field lets you reserve the right height for the image while waiting for it to load. It's not meant to override the built-in aspect ratio of the image. If unset, the server fills it by prefetching the image.

	ImageUrl string `json:"imageUrl,omitempty\"` // The URL of the image.

	OnClick OnClick `json:"onClick,omitempty\"` // The `onclick` action.

}

// An image button with an `onclick` action.
type ImageButton struct {
	Icon string `json:"icon,omitempty\"` // The icon specified by an `enum` that indices to an icon provided by Chat API.

	IconUrl string `json:"iconUrl,omitempty\"` // The icon specified by a URL.

	Name string `json:"name,omitempty\"` // The name of this `image_button` that's used for accessibility. Default value is provided if this name isn't specified.

	OnClick OnClick `json:"onClick,omitempty\"` // The `onclick` action.

}

// Types of data that users can [input on cards or dialogs](https://developers.google.com/chat/ui/read-form-data). The input type depends on the type of values that the widget accepts.
type Inputs struct {
	DateInput DateInput `json:"dateInput,omitempty\"` // Date input values from a [`DateTimePicker`](https://developers.google.com/chat/api/reference/rest/v1/cards#DateTimePicker) widget that only accepts date values.

	DateTimeInput DateTimeInput `json:"dateTimeInput,omitempty\"` // Date and time input values from a [`DateTimePicker`](https://developers.google.com/chat/api/reference/rest/v1/cards#DateTimePicker) widget that accepts both a date and time.

	StringInputs StringInputs `json:"stringInputs,omitempty\"` // A list of strings that represent the values that the user inputs in a widget. If the widget only accepts one value, such as a [`TextInput`](https://developers.google.com/chat/api/reference/rest/v1/cards#TextInput) widget, the list contains one string object. If the widget accepts multiple values, such as a [`SelectionInput`](https://developers.google.com/chat/api/reference/rest/v1/cards#selectioninput) widget of checkboxes, the list contains a string object for each value that the user inputs or selects.

	TimeInput TimeInput `json:"timeInput,omitempty\"` // Time input values from a [`DateTimePicker`](https://developers.google.com/chat/api/reference/rest/v1/cards#DateTimePicker) widget that only accepts time values.

}

// A UI element contains a key (label) and a value (content). This element can also contain some actions such as `onclick` button.
type KeyValue struct {
	BottomLabel string `json:"bottomLabel,omitempty\"` // The text of the bottom label. Formatted text supported. For more information about formatting text, see [Formatting text in Google Chat apps](https://developers.google.com/workspace/chat/format-messages#card-formatting) and [Formatting text in Google Workspace Add-ons](https://developers.google.com/apps-script/add-ons/concepts/widgets#text_formatting).

	Button Button `json:"button,omitempty\"` // A button that can be clicked to trigger an action.

	Content string `json:"content,omitempty\"` // The text of the content. Formatted text supported and always required. For more information about formatting text, see [Formatting text in Google Chat apps](https://developers.google.com/workspace/chat/format-messages#card-formatting) and [Formatting text in Google Workspace Add-ons](https://developers.google.com/apps-script/add-ons/concepts/widgets#text_formatting).

	ContentMultiline bool `json:"contentMultiline,omitempty\"` // If the content should be multiline.

	Icon string `json:"icon,omitempty\"` // An enum value that's replaced by the Chat API with the corresponding icon image.

	IconUrl string `json:"iconUrl,omitempty\"` // The icon specified by a URL.

	OnClick OnClick `json:"onClick,omitempty\"` // The `onclick` action. Only the top label, bottom label, and content region are clickable.

	TopLabel string `json:"topLabel,omitempty\"` // The text of the top label. Formatted text supported. For more information about formatting text, see [Formatting text in Google Chat apps](https://developers.google.com/workspace/chat/format-messages#card-formatting) and [Formatting text in Google Workspace Add-ons](https://developers.google.com/apps-script/add-ons/concepts/widgets#text_formatting).

}

// A response to list custom emojis.
type ListCustomEmojisResponse struct {
	CustomEmojis []CustomEmoji `json:"customEmojis,omitempty\"` // Unordered list. List of custom emojis.

	NextPageToken string `json:"nextPageToken,omitempty\"` // A token that you can send as `pageToken` to retrieve the next page of results. If empty, there are no subsequent pages.

}

// Response to list memberships of the space.
type ListMembershipsResponse struct {
	Memberships []Membership `json:"memberships,omitempty\"` // Unordered list. List of memberships in the requested (or first) page.

	NextPageToken string `json:"nextPageToken,omitempty\"` // A token that you can send as `pageToken` to retrieve the next page of results. If empty, there are no subsequent pages.

}

// Response message for listing message pins.
type ListMessagePinsResponse struct {
	MessagePins []MessagePin `json:"messagePins,omitempty\"` // The pinned messages from the specified space.

	NextPageToken string `json:"nextPageToken,omitempty\"` // You can send a token as `pageToken` to retrieve the next page of results. If empty, there are no subsequent pages.

}

// Response message for listing messages.
type ListMessagesResponse struct {
	Messages []Message `json:"messages,omitempty\"` // List of messages.

	NextPageToken string `json:"nextPageToken,omitempty\"` // You can send a token as `pageToken` to retrieve the next page of results. If empty, there are no subsequent pages.

}

// Response to a list reactions request.
type ListReactionsResponse struct {
	NextPageToken string `json:"nextPageToken,omitempty\"` // Continuation token to retrieve the next page of results. It's empty for the last page of results.

	Reactions []Reaction `json:"reactions,omitempty\"` // List of reactions in the requested (or first) page.

}

// Response message for listing section items.
type ListSectionItemsResponse struct {
	NextPageToken string `json:"nextPageToken,omitempty\"` // A token, which can be sent as `page_token` to retrieve the next page. If this field is omitted, there are no subsequent pages.

	SectionItems []SectionItem `json:"sectionItems,omitempty\"` // The section items from the specified section.

}

// Response message for listing sections.
type ListSectionsResponse struct {
	NextPageToken string `json:"nextPageToken,omitempty\"` // A token, which can be sent as `page_token` to retrieve the next page. If this field is omitted, there are no subsequent pages.

	Sections []GoogleChatV1Section `json:"sections,omitempty\"` // The sections from the specified user.

}

// Response message for listing space events.
type ListSpaceEventsResponse struct {
	NextPageToken string `json:"nextPageToken,omitempty\"` // Continuation token used to fetch more events. If this field is omitted, there are no subsequent pages.

	SpaceEvents []SpaceEvent `json:"spaceEvents,omitempty\"` // Results are returned in chronological order (oldest event first). Note: The `permissionSettings` field is not returned in the Space object for list requests.

}

// The response for a list spaces request.
type ListSpacesResponse struct {
	NextPageToken string `json:"nextPageToken,omitempty\"` // You can send a token as `pageToken` to retrieve the next page of results. If empty, there are no subsequent pages.

	Spaces []Space `json:"spaces,omitempty\"` // List of spaces in the requested (or first) page. Note: The `permissionSettings` field is not returned in the Space object for list requests.

}

// Response message for ListThreads.
type ListThreadsResponse struct {
	NextPageToken string `json:"nextPageToken,omitempty\"` // A token that can be sent as `pageToken` to retrieve the next page of results. If empty, there are no subsequent pages.

	Threads []Thread `json:"threads,omitempty\"` // List of threads. Ordered in reverse chronological order based on the thread creation timestamp.

}

// Request message for the `MarkAsActive` method.
type MarkAsActiveRequest struct {
	ExpireTime string `json:"expireTime,omitempty\"` // The absolute timestamp when the ACTIVE state expires.

	Ttl string `json:"ttl,omitempty\"` // The duration from the current time until the ACTIVE state expires. Using a short TTL can effectively reset the user's state to be based on activity after this brief duration.

}

// Request message for the `MarkAsAway` method.
type MarkAsAwayRequest struct {
}

// Request message for the `MarkAsDoNotDisturb` method.
type MarkAsDoNotDisturbRequest struct {
	ExpireTime string `json:"expireTime,omitempty\"` // The absolute timestamp when the DND state expires.

	Ttl string `json:"ttl,omitempty\"` // The duration from the current time until the DND state expires.

}

// A matched URL in a Chat message. Chat apps can preview matched URLs. For more information, see [Preview links](https://developers.google.com/chat/how-tos/preview-links).
type MatchedUrl struct {
	Url string `json:"url,omitempty\"` // Output only. The URL that was matched.

}

// Media resource.
type Media struct {
	ResourceName string `json:"resourceName,omitempty\"` // Name of the media resource.

}

// Data for Meet space links.
type MeetSpaceLinkData struct {
	HuddleStatus string `json:"huddleStatus,omitempty\"` // Optional. Output only. If the Meet is a Huddle, indicates the status of the huddle. Otherwise, this is unset.

	MeetingCode string `json:"meetingCode,omitempty\"` // Meeting code of the linked Meet space.

	TypeValue string `json:"type,omitempty\"` // Indicates the type of the Meet space.

}

// Represents a membership relation in Google Chat, such as whether a user or Chat app is invited to, part of, or absent from a space.
type Membership struct {
	Affiliation string `json:"affiliation,omitempty\"` // Output only. A user's relationship to the Workspace organization that owns the space. In spaces owned by consumer accounts, the affiliation of all members is `EXTERNAL`.

	CreateTime string `json:"createTime,omitempty\"` // Optional. Immutable. The creation time of the membership, such as when a member joined or was invited to join a space. This field is output only, except when used to import historical memberships in import mode spaces.

	DeleteTime string `json:"deleteTime,omitempty\"` // Optional. Immutable. The deletion time of the membership, such as when a member left or was removed from a space. This field is output only, except when used to import historical memberships in import mode spaces.

	GroupMember Group `json:"groupMember,omitempty\"` // Optional. The Google Group the membership corresponds to. Reading or mutating memberships for Google Groups requires [user authentication](https://developers.google.com/workspace/chat/authenticate-authorize-chat-user).

	Member User `json:"member,omitempty\"` // Optional. The Google Chat user or app the membership corresponds to. If your Chat app [authenticates as a user](https://developers.google.com/workspace/chat/authenticate-authorize-chat-user), the output only populates the [user](https://developers.google.com/workspace/chat/api/reference/rest/v1/User) `name` and `type` fields for both internal and external users, unless they are members of the space or have a prior affinity, like a direct message (DM) conversation, with the calling user.

	Name string `json:"name,omitempty\"` // Identifier. Resource name of the membership, assigned by the server. Format: `spaces/{space}/members/{member}`

	Role string `json:"role,omitempty\"` // Optional. User's role within a Chat space, which determines their permitted actions in the space. This field can only be used as input in `UpdateMembership`.

	State string `json:"state,omitempty\"` // Output only. State of the membership.

}

// Event payload for multiple new memberships. Event type: `google.workspace.chat.membership.v1.batchCreated`
type MembershipBatchCreatedEventData struct {
	Memberships []MembershipCreatedEventData `json:"memberships,omitempty\"` // A list of new memberships.

}

// Event payload for multiple deleted memberships. Event type: `google.workspace.chat.membership.v1.batchDeleted`
type MembershipBatchDeletedEventData struct {
	Memberships []MembershipDeletedEventData `json:"memberships,omitempty\"` // A list of deleted memberships.

}

// Event payload for multiple updated memberships. Event type: `google.workspace.chat.membership.v1.batchUpdated`
type MembershipBatchUpdatedEventData struct {
	Memberships []MembershipUpdatedEventData `json:"memberships,omitempty\"` // A list of updated memberships.

}

// Represents the count of memberships of a space, grouped into categories.
type MembershipCount struct {
	JoinedDirectHumanUserCount int `json:"joinedDirectHumanUserCount,omitempty\"` // Output only. Count of human users that have directly joined the space, not counting users joined by having membership in a joined group.

	JoinedGroupCount int `json:"joinedGroupCount,omitempty\"` // Output only. Count of all groups that have directly joined the space.

}

// Event payload for a new membership. Event type: `google.workspace.chat.membership.v1.created`.
type MembershipCreatedEventData struct {
	Membership Membership `json:"membership,omitempty\"` // The new membership.

}

// Event payload for a deleted membership. Event type: `google.workspace.chat.membership.v1.deleted`
type MembershipDeletedEventData struct {
	Membership Membership `json:"membership,omitempty\"` // The deleted membership. Only the `name` and `state` fields are populated.

}

// Event payload for an updated membership. Event type: `google.workspace.chat.membership.v1.updated`
type MembershipUpdatedEventData struct {
	Membership Membership `json:"membership,omitempty\"` // The updated membership.

}

// A message in a Google Chat space.
type Message struct {
	AccessoryWidgets []AccessoryWidget `json:"accessoryWidgets,omitempty\"` // Optional. One or more interactive widgets that appear at the bottom of a message. You can add accessory widgets to messages that contain text, cards, or both text and cards. Not supported for messages that contain dialogs. For details, see [Add interactive widgets at the bottom of a message](https://developers.google.com/workspace/chat/create-messages#add-accessory-widgets). Creating a message with accessory widgets requires [app authentication] (https://developers.google.com/workspace/chat/authenticate-authorize-chat-app).

	ActionResponse ActionResponse `json:"actionResponse,omitempty\"` // Input only. Parameters that a Chat app can use to configure how its response is posted.

	Annotations []Annotation `json:"annotations,omitempty\"` // Output only. Annotations can be associated with the plain-text body of the message or with chips that link to Google Workspace resources like Google Docs or Sheets with `start_index` and `length` of 0.

	ArgumentText string `json:"argumentText,omitempty\"` // Output only. Plain-text body of the message with all Chat app mentions stripped out.

	AttachedGifs []AttachedGif `json:"attachedGifs,omitempty\"` // Output only. GIF images that are attached to the message.

	Attachment []Attachment `json:"attachment,omitempty\"` // Optional. User-uploaded attachment.

	Cards []Card `json:"cards,omitempty\"` // Deprecated: Use `cards_v2` instead. Rich, formatted, and interactive cards that you can use to display UI elements such as: formatted texts, buttons, and clickable images. Cards are normally displayed below the plain-text body of the message. `cards` and `cards_v2` can have a maximum size of 32 KB.

	CardsV2 []CardWithId `json:"cardsV2,omitempty\"` // Optional. An array of [cards](https://developers.google.com/workspace/chat/api/reference/rest/v1/cards). Chat apps can create cards with [app authentication](https://developers.google.com/workspace/chat/authenticate-authorize-chat-app). As part of the [Developer Preview Program](https://developers.google.com/workspace/preview), if your Chat app [authenticates as a user](https://developers.google.com/workspace/chat/authenticate-authorize-chat-user), it can create card messages. If your Chat app is not part of Developer Preview Program, it can't create cards with user authentication. To learn how to create a message that contains cards, see [Send a message](https://developers.google.com/workspace/chat/create-messages). [Card builder](https://addons.gsuite.google.com/uikit/builder)

	ClientAssignedMessageId string `json:"clientAssignedMessageId,omitempty\"` // Optional. A custom ID for the message. You can use field to identify a message, or to get, delete, or update a message. To set a custom ID, specify the [`messageId`](https://developers.google.com/workspace/chat/api/reference/rest/v1/spaces.messages/create#body.QUERY_PARAMETERS.message_id) field when you create the message. For details, see [Name a message](https://developers.google.com/workspace/chat/create-messages#name_a_created_message).

	CreateTime string `json:"createTime,omitempty\"` // Optional. Immutable. For spaces created in Chat, the time at which the message was created. This field is output only, except when used in import mode spaces. For import mode spaces, set this field to the historical timestamp at which the message was created in the source in order to preserve the original creation time.

	DeleteTime string `json:"deleteTime,omitempty\"` // Output only. The time at which the message was deleted in Google Chat. If the message is never deleted, this field is empty.

	DeletionMetadata DeletionMetadata `json:"deletionMetadata,omitempty\"` // Output only. Information about a deleted message. A message is deleted when `delete_time` is set.

	Elements Elements `json:"elements,omitempty\"` // Optional. Additional message components, including inline `citations` (where each citation is associated with a specific portion of the message text) and `cited_sources` (which are general references used to generate the response and are not directly linked to specific segments of the text). On input, provide `elements` when creating or updating a message. On output, both `citations` and `cited_sources` are populated when reading a message that contains them. Callers can read structured citation metadata from `elements`, while `formatted_text` also includes inline citation tags or source links depending on `markup_syntax`. These differ from `annotations`, which are output-only and offer supplementary information tied to message fragments or the entire message text.

	EmojiReactionSummaries []EmojiReactionSummary `json:"emojiReactionSummaries,omitempty\"` // Output only. The list of emoji reaction summaries on the message.

	FallbackText string `json:"fallbackText,omitempty\"` // Optional. A plain-text description of the message's cards, used when the actual cards can't be displayed—for example, mobile notifications.

	FormattedText string `json:"formattedText,omitempty\"` // Output only. Contains the message `text` with markups added to communicate formatting. This field might not capture all formatting visible in the UI, but includes the following: * [Markup syntax](https://developers.google.com/workspace/chat/format-messages) for bold, italic, strikethrough, monospace, monospace block, bulleted list, and block quote. * [User mentions](https://developers.google.com/workspace/chat/format-messages#messages-@mention) using the format ``. * Custom hyperlinks using the format `<{url}|{rendered_text}>` where the first string is the URL and the second is the rendered text—for example, ``. * Custom emoji using the format `:{emoji_name}:`—for example, `:smile:`. This doesn't apply to Unicode emoji, such as `U+1F600` for a grinning face emoji. * Bullet list items using asterisks (`*`)—for example, `* item`. For more information, see [View text formatting sent in a message](https://developers.google.com/workspace/chat/format-messages#view_text_formatting_sent_in_a_message)

	LastUpdateTime string `json:"lastUpdateTime,omitempty\"` // Output only. The time at which the message was last edited by a user. If the message has never been edited, this field is empty.

	MarkupSyntax string `json:"markupSyntax,omitempty\"` // Optional. Specifies how the server interprets the message `text` field content when creating a message or updating the `text` field of a message. When calling `UpdateMessage`, set `markup_syntax` and `text` on the `Message` resource and include `text` (not `markup_syntax`) in `update_mask`.

	MatchedUrl MatchedUrl `json:"matchedUrl,omitempty\"` // Output only. A URL in the Chat message `text` field that matches a link preview pattern. For more information, see [Preview links](https://developers.google.com/workspace/chat/preview-links).

	Name string `json:"name,omitempty\"` // Identifier. Resource name of the message. Format: `spaces/{space}/messages/{message}` Where `{space}` is the ID of the space where the message is posted and `{message}` is a system-assigned ID for the message. For example, `spaces/AAAAAAAAAAA/messages/BBBBBBBBBBB.BBBBBBBBBBB`. If you set a custom ID when you create a message, you can use this ID to specify the message in a request by replacing `{message}` with the value from the `clientAssignedMessageId` field. For example, `spaces/AAAAAAAAAAA/messages/client-custom-name`. For details, see [Name a message](https://developers.google.com/workspace/chat/create-messages#name_a_created_message).

	PrivateMessageViewer User `json:"privateMessageViewer,omitempty\"` // Optional. Immutable. Input for creating a message, otherwise output only. The user that can view the message. When set, the message is private and only visible to the specified user and the Chat app. To include this field in your request, you must call the Chat API using [app authentication](https://developers.google.com/workspace/chat/authenticate-authorize-chat-app) and omit the following: * [Attachments](https://developers.google.com/workspace/chat/api/reference/rest/v1/spaces.messages.attachments) For details, see [Send a message privately](https://developers.google.com/workspace/chat/create-messages#private).

	QuotedMessageMetadata QuotedMessageMetadata `json:"quotedMessageMetadata,omitempty\"` // Optional. Information about a message that another message quotes. When you create a message, you can quote messages within the same thread, or quote a root message to create a new root message. However, you can't quote a message reply from a different thread. When you update a message, you can't add or replace the `quotedMessageMetadata` field, but you can remove it. For example usage, see [Quote another message](https://developers.google.com/workspace/chat/create-messages#quote-a-message).

	Sender User `json:"sender,omitempty\"` // Output only. The user who created the message. If your Chat app [authenticates as a user](https://developers.google.com/workspace/chat/authenticate-authorize-chat-user), the output only populates the [user](https://developers.google.com/workspace/chat/api/reference/rest/v1/User) `name` and `type` fields for both internal and external users, unless they are members of the space or have a prior affinity, like a direct message (DM) conversation, with the calling user.

	Silent bool `json:"silent,omitempty\"` // Output only. Whether this is a silent message. Silent messages are messages where Chat suppresses push notifications for recipients.

	SlashCommand SlashCommand `json:"slashCommand,omitempty\"` // Output only. Slash command information, if applicable.

	Space Space `json:"space,omitempty\"` // Output only. If your Chat app [authenticates as a user](https://developers.google.com/workspace/chat/authenticate-authorize-chat-user), the output only populates the [space](https://developers.google.com/workspace/chat/api/reference/rest/v1/spaces) `name`.

	Text string `json:"text,omitempty\"` // Optional. Plain-text body of the message. The first link to an image, video, or web page generates a [preview chip](https://developers.google.com/workspace/chat/preview-links). You can also [@mention a Google Chat user](https://developers.google.com/workspace/chat/format-messages#messages-@mention), or everyone in the space. To learn about creating text messages, see [Send a message](https://developers.google.com/workspace/chat/create-messages).

	Thread Thread `json:"thread,omitempty\"` // The thread the message belongs to. For example usage, see [Start or reply to a message thread](https://developers.google.com/workspace/chat/create-messages#create-message-thread).

	ThreadReply bool `json:"threadReply,omitempty\"` // Output only. When `true`, the message is a response in a reply thread. When `false`, the message is visible in the space's top-level conversation as either the first message of a thread or a message with no threaded replies. If the space doesn't support reply in threads, this field is always `false`.

}

// Event payload for multiple new messages. Event type: `google.workspace.chat.message.v1.batchCreated`
type MessageBatchCreatedEventData struct {
	Messages []MessageCreatedEventData `json:"messages,omitempty\"` // A list of new messages.

}

// Event payload for multiple deleted messages. Event type: `google.workspace.chat.message.v1.batchDeleted`
type MessageBatchDeletedEventData struct {
	Messages []MessageDeletedEventData `json:"messages,omitempty\"` // A list of deleted messages.

}

// Event payload for multiple updated messages. Event type: `google.workspace.chat.message.v1.batchUpdated`
type MessageBatchUpdatedEventData struct {
	Messages []MessageUpdatedEventData `json:"messages,omitempty\"` // A list of updated messages.

}

// Event payload for a new message. Event type: `google.workspace.chat.message.v1.created`
type MessageCreatedEventData struct {
	Message Message `json:"message,omitempty\"` // The new message.

}

// Event payload for a deleted message. Event type: `google.workspace.chat.message.v1.deleted`
type MessageDeletedEventData struct {
	Message Message `json:"message,omitempty\"` // The deleted message. Only the `name`, `createTime`, and `deletionMetadata` fields are populated.

}

// A pin on a Chat message. For more information see [Pin a message](https://support.google.com/chat?p=chat-board-hc).
type MessagePin struct {
	Message string `json:"message,omitempty\"` // Required. Immutable. The resource name of the message that is pinned. Format: `spaces/{space}/messages/{message}`

	Name string `json:"name,omitempty\"` // Identifier. The resource name of the message pin. Format: `spaces/{space}/messagePins/{message_pin}` The resource ID component matches the resource ID component of the message. For example, a message with `spaces/AAA/messages/bbb.ccc` corresponds to the message pin with the resource name `spaces/AAA/messagePins/bbb.ccc`.

}

// Event payload for an updated message. Event type: `google.workspace.chat.message.v1.updated`
type MessageUpdatedEventData struct {
	Message Message `json:"message,omitempty\"` // The updated message.

}

// Request message for moving a section item across sections.
type MoveSectionItemRequest struct {
	TargetSection string `json:"targetSection,omitempty\"` // Required. The resource name of the section to move the section item to. Format: `users/{user}/sections/{section}`

}

// Response message for moving a section item.
type MoveSectionItemResponse struct {
	SectionItem SectionItem `json:"sectionItem,omitempty\"` // The updated section item.

}

// An `onclick` action (for example, open a link).
type OnClick struct {
	Action FormAction `json:"action,omitempty\"` // A form action is triggered by this `onclick` action if specified.

	OpenLink OpenLink `json:"openLink,omitempty\"` // This `onclick` action triggers an open link action if specified.

}

// A link that opens a new window.
type OpenLink struct {
	Url string `json:"url,omitempty\"` // The URL to open.

}

// Represents a space permission setting.
type PermissionSetting struct {
	AssistantManagersAllowed bool `json:"assistantManagersAllowed,omitempty\"` // Optional. Whether space managers `ROLE_ASSISTANT_MANAGER`) have this permission.

	ManagersAllowed bool `json:"managersAllowed,omitempty\"` // Optional. Whether space owners (`ROLE_MANAGER`) have this permission.

	MembersAllowed bool `json:"membersAllowed,omitempty\"` // Optional. Whether basic space members (`ROLE_MEMBER`) have this permission.

}

// [Permission settings](https://support.google.com/chat/answer/13340792) that you can specify when updating an existing named space. To set permission settings when creating a space, specify the `PredefinedPermissionSettings` field in your request.
type PermissionSettings struct {
	ManageApps PermissionSetting `json:"manageApps,omitempty\"` // Optional. Setting for managing apps in a space.

	ManageMembersAndGroups PermissionSetting `json:"manageMembersAndGroups,omitempty\"` // Optional. Setting for managing members and groups in a space.

	ManageWebhooks PermissionSetting `json:"manageWebhooks,omitempty\"` // Optional. Setting for managing webhooks in a space.

	ModifySpaceDetails PermissionSetting `json:"modifySpaceDetails,omitempty\"` // Optional. Setting for updating space name, avatar, description and guidelines.

	PostMessages PermissionSetting `json:"postMessages,omitempty\"` // Output only. Setting for posting messages in a space.

	ReplyMessages PermissionSetting `json:"replyMessages,omitempty\"` // Optional. Setting for replying to messages in a space.

	ToggleHistory PermissionSetting `json:"toggleHistory,omitempty\"` // Optional. Setting for toggling space history on and off.

	UseAtMentionAll PermissionSetting `json:"useAtMentionAll,omitempty\"` // Optional. Setting for using @all in a space.

	ViewSpaceMembership PermissionSetting `json:"viewSpaceMembership,omitempty\"` // Optional. Setting for viewing space membership. Must be specified together with `AccessPermissionSettings.view_space_membership_setting` in the update mask and request body when updating who can view space membership. When restricting view access to specific roles (for example, space managers or assistant managers only), specify the desired role permissions here and provide an empty `AccessPermissionSettings.view_space_membership_setting` in the same request. If a target audience is configured in `AccessPermissionSettings.view_space_membership_setting`, this setting must be granted to all members.

}

// Request message for positioning a section.
type PositionSectionRequest struct {
	RelativePosition string `json:"relativePosition,omitempty\"` // Optional. The relative position of the section in the list of sections.

	SortOrder int `json:"sortOrder,omitempty\"` // Optional. The absolute position of the section in the list of sections. The position must be greater than 0. If the position is greater than the number of sections, the section will be appended to the end of the list. This operation inserts the section at the given position and shifts the original section at that position, and those below it, to the next position.

}

// Response message for positioning a section.
type PositionSectionResponse struct {
	Section GoogleChatV1Section `json:"section,omitempty\"` // The updated section.

}

// A principal representing an entity granted access.
type Principal struct {
	Audience Audience `json:"audience,omitempty\"` // An audience.

}

// Information about a message that another message quotes. When you update a message, you can't add or replace the `quotedMessageMetadata` field, but you can remove it. For example usage, see [Quote another message](https://developers.google.com/workspace/chat/create-messages#quote-a-message).
type QuotedMessageMetadata struct {
	ForwardedMetadata ForwardedMetadata `json:"forwardedMetadata,omitempty\"` // Output only. Metadata about the source space of the quoted message. Populated only for FORWARD quote type.

	LastUpdateTime string `json:"lastUpdateTime,omitempty\"` // Required. The timestamp when the quoted message was created or when the quoted message was last updated. If the message was edited, use this field, `last_update_time`. If the message was never edited, use `create_time`. If `last_update_time` doesn't match the latest version of the quoted message, the request fails.

	Name string `json:"name,omitempty\"` // Required. Resource name of the message that is quoted. Format: `spaces/{space}/messages/{message}`

	QuoteType string `json:"quoteType,omitempty\"` // Optional. Specifies the quote type. If not set, defaults to REPLY in the message read/write path for backward compatibility.

	QuotedMessageSnapshot QuotedMessageSnapshot `json:"quotedMessageSnapshot,omitempty\"` // Output only. A snapshot of the quoted message's content.

}

// Provides a snapshot of the content of the quoted message at the time of quoting or forwarding
type QuotedMessageSnapshot struct {
	Annotations []Annotation `json:"annotations,omitempty\"` // Output only. Annotations parsed from the text body of the quoted message. Populated only for FORWARD quote type.

	Attachments []Attachment `json:"attachments,omitempty\"` // Output only. Attachments that were part of the quoted message. These are copies of the quoted message's attachment metadata. Populated only for FORWARD quote type.

	FormattedText string `json:"formattedText,omitempty\"` // Output only. Contains the quoted message `text` with markups added to support rich formatting like hyperlinks,custom emojis, markup, etc. Populated only for FORWARD quote type.

	Sender string `json:"sender,omitempty\"` // Output only. The quoted message's author name. Populated for both REPLY & FORWARD quote types.

	Text string `json:"text,omitempty\"` // Output only. Snapshot of the quoted message's text content.

}

// A reaction to a message.
type Reaction struct {
	Emoji Emoji `json:"emoji,omitempty\"` // Required. The emoji used in the reaction.

	Name string `json:"name,omitempty\"` // Identifier. The resource name of the reaction. Format: `spaces/{space}/messages/{message}/reactions/{reaction}`

	User User `json:"user,omitempty\"` // Output only. The user who created the reaction. When a Chat app creates a reaction with [app authentication](https://developers.google.com/workspace/chat/authenticate-authorize-chat-app), the user `type` is `BOT`.

}

// Event payload for multiple new reactions. Event type: `google.workspace.chat.reaction.v1.batchCreated`
type ReactionBatchCreatedEventData struct {
	Reactions []ReactionCreatedEventData `json:"reactions,omitempty\"` // A list of new reactions.

}

// Event payload for multiple deleted reactions. Event type: `google.workspace.chat.reaction.v1.batchDeleted`
type ReactionBatchDeletedEventData struct {
	Reactions []ReactionDeletedEventData `json:"reactions,omitempty\"` // A list of deleted reactions.

}

// Event payload for a new reaction. Event type: `google.workspace.chat.reaction.v1.created`
type ReactionCreatedEventData struct {
	Reaction Reaction `json:"reaction,omitempty\"` // The new reaction.

}

// Event payload for a deleted reaction. Type: `google.workspace.chat.reaction.v1.deleted`
type ReactionDeletedEventData struct {
	Reaction Reaction `json:"reaction,omitempty\"` // The deleted reaction.

}

// Request message for ReplaceMessageCards API method.
type ReplaceMessageCardsRequest struct {
	CardsV2 []CardWithId `json:"cardsV2,omitempty\"` // Optional. An array of [cards](https://developers.google.com/workspace/chat/api/reference/rest/v1/cards) to be included in the message. These cards will replace the existing cards of the message. If empty, the original cards included in the message will be cleared.

}

// Response message for ReplaceMessageCards API.
type ReplaceMessageCardsResponse struct {
}

// A rich link to a resource. Rich links can be associated with the plain-text body of the message or represent chips that link to Google Workspace resources like Google Docs or Sheets with `start_index` and `length` of 0.
type RichLinkMetadata struct {
	CalendarEventLinkData CalendarEventLinkData `json:"calendarEventLinkData,omitempty\"` // Data for a Calendar event link.

	ChatSpaceLinkData ChatSpaceLinkData `json:"chatSpaceLinkData,omitempty\"` // Data for a chat space link.

	DriveLinkData DriveLinkData `json:"driveLinkData,omitempty\"` // Data for a drive link.

	MeetSpaceLinkData MeetSpaceLinkData `json:"meetSpaceLinkData,omitempty\"` // Data for a Meet space link.

	RichLinkType string `json:"richLinkType,omitempty\"` // The rich link type.

	Uri string `json:"uri,omitempty\"` // The URI of this link.

}

// A single result item from a message search.
type SearchMessageResult struct {
	Message Message `json:"message,omitempty\"` // The matched message.

	Read bool `json:"read,omitempty\"` // Indicates if the matched message is read by the calling user. Only returned if the request view is `SEARCH_MESSAGES_VIEW_FULL` and the calling credentials include one of the following [authorization scopes](https://developers.google.com/workspace/chat/authenticate-authorize#chat-api-scopes): - `https://www.googleapis.com/auth/chat.users.readstate.readonly` - `https://www.googleapis.com/auth/chat.users.readstate`

	SpaceMuteSetting string `json:"spaceMuteSetting,omitempty\"` // The mute setting of the calling user for the space where the message is posted. The caller app can use this information to decide how to process the message depending on whether the space is muted for the user or not. Only returned if the request view is `SEARCH_MESSAGES_VIEW_FULL` and the calling credentials include the following [authorization scope](https://developers.google.com/workspace/chat/authenticate-authorize#chat-api-scopes): - `https://www.googleapis.com/auth/chat.users.spacesettings`

}

// Request message for searching messages.
type SearchMessagesRequest struct {
	Filter string `json:"filter,omitempty\"` // Required. A search query. The query can specify one or more search keywords, which are used to filter the results, You can also filter the results using the following message fields: - `create_time`: Accepts a timestamp in [RFC-3339](https://www.rfc-editor.org/rfc/rfc3339) format and the supported comparison operators are: `<` and `>=`. - `sender.name`: The resource name of the sender (`users/{user}`). Only supports `=`. You can use the e-mail as an alias for `{user}`. For example, `users/example@gmail.com`, where `example@gmail.com` is the e-mail of the Google Chat user. - `space.name`: The resource name of the space where the message is posted. (`spaces/{space}`). Only supports `=`. If this filter is not set, the search is performed across all direct messages and spaces the user has access to as a space member. - `space.display_name`: Supports the operator `:` (has) and filters spaces based on a partial match of their display name. Results are limited to the top five space matches. For example, `space.display_name:Project` searches for messages in the top five spaces that contain the word "Project" in their display names. - `space.space_type`: The type of the space. Only supports `=`. For example, `space.space_type="DIRECT_MESSAGE"` returns only messages from direct messages. The possible values are `DIRECT_MESSAGE`, `GROUP_CHAT`, and `SPACE`. - `attachment`: Supports the operator `:*` (has any) to check for the presence of attachments. If `attachment:*` is specified, only messages that have at least one attachment are returned. - `annotations.user_mentions.user.name`: The resource name of the mentioned user (`users/{user}`). Only supports `:` (has). For example: `annotations.user_mentions.user.name:"users/1234567890"` returns only messages that contain a mention to the specified user. Alternatively, the alias `me` can be used to filter for messages that mention the caller user, for example: `annotations.user_mentions.user.name:users/me`. You can also use the e-mail as an alias for `{user}`, for example, `users/example@gmail.com`. For advanced filtering, the following functions are also available: - `has_link()`: Returns only messages that have at least one hyperlink in the message text. - `is_unread()`: Filters out messages that have been read by the calling user. Using the `space.display_name` or the `space.space_type` filters requires that the calling credentials include one of the following [authorization scopes](https://developers.google.com/workspace/chat/authenticate-authorize#chat-api-scopes): - `https://www.googleapis.com/auth/chat.spaces.readonly` - `https://www.googleapis.com/auth/chat.spaces` Using the `is_unread()` filter requires that the calling credentials include one of the following [authorization scopes](https://developers.google.com/workspace/chat/authenticate-authorize#chat-api-scopes): - `https://www.googleapis.com/auth/chat.users.readstate.readonly` - `https://www.googleapis.com/auth/chat.users.readstate` Across different fields, only `AND` operators are supported. A valid example is `sender.name = "users/1234567890" AND is_unread()`. The word `AND` is optional and is implied if omitted. For example, `sender.name = "users/1234567890" is_unread()` is valid and is equivalent to the previous example. An invalid example is `sender.name = "users/1234567890" OR is_unread()` because `OR` is not supported between different fields. Among the same field: - `create_time` supports only `AND`, and can only be used to represent an interval, such as `create_time >= "2022-01-01T00:00:00+00:00" AND create_time < "2023-01-01T00:00:00+00:00"`. - `sender.name` supports only the `OR` operator, for example: `sender.name = "users/1234567890" OR sender.name = "users/0987654321"`. - `space.name` supports only the `OR` operator, for example: `space.name = "spaces/ABCDEFGH" OR space.name = "spaces/QWERTYUI"`. - `space.display_name` supports the operators `AND` and `OR`, but not a mix of both. For example: `space.display_name:Project AND space.display_name:Tasks` returns messages that are in spaces with display names containing both `Project` and `Tasks`, whereas `space.display_name:Project OR space.display_name:Tasks` returns messages that are in spaces with display names containing either `Project` or `Tasks` or both. - `space.space_type` supports only the `OR` operator, for example: `space.space_type = "DIRECT_MESSAGE" OR space.space_type = "GROUP_CHAT"`. - `annotations.user_mentions.user.name` supports the operators `AND` and `OR`, but not a mix of both. For example: `annotations.user_mentions.user.name:"users/1234567890" AND annotations.user_mentions.user.name:"users/0987654321"` returns only messages that mentions both users, whereas `annotations.user_mentions.user.name:"users/1234567890" OR annotations.user_mentions.user.name:"users/0987654321"` returns messages that mention either user or both. Parentheses are required to disambiguate operator precedence when combining `AND` and `OR` operators in the same query. For example: `(sender.name="users/me" OR sender.name="users/123456") AND is_unread()`. Otherwise, parentheses are optional. The following example queries are valid: ``` "Pending reports" AND create_time >= "2023-01-01T00:00:00Z" sender.name = "users/example@gmail.com" annotations.user_mentions.user.name:"users/0987654321" attachment:* AND space.name = "spaces/ABCDEFGH" tasks AND is_unread() AND sender.name = "users/1234567890" "things to do" "urgent" (sender.name = "users/1234567890") AND (create_time < "2023-05-01T00:00:00Z") tasks AND space.name = "spaces/ABCDEFGH" AND has_link() "project one" is_unread() space.display_name:Project tasks ``` The maximum query length is 1,000 characters. Invalid queries are rejected by the server with an `INVALID_ARGUMENT` error.

	MarkupSyntax string `json:"markupSyntax,omitempty\"` // Optional. Specifies the desired output syntax for the Chat message `formatted_text` field.

	OrderBy string `json:"orderBy,omitempty\"` // Optional. How the results list is ordered. Supported attributes to order by are: - `create_time`: Sorts the results by the time of the message creation. Default value. - `relevance`: Sorts the results by relevance. [Developer Preview](https://developers.google.com/workspace/preview). The default ordering is `create_time desc`. Only a single order per query (`create_time` or `relevance`) is supported. Only descending order (`desc`) is supported, and it must be specified after the order attribute.

	PageSize int `json:"pageSize,omitempty\"` // Optional. The maximum number of results to return. The service may return fewer than this value. If unspecified, at most 25 are returned. The maximum value is 100. If you use a value more than 100, it's automatically changed to 100.

	PageToken string `json:"pageToken,omitempty\"` // Optional. A token, received from the previous search messages call. Provide this parameter to retrieve the subsequent page. When paginating, all other parameters provided should match the call that provided the page token. Passing different values to the other parameters might lead to unexpected results.

	View string `json:"view,omitempty\"` // Optional. Specifies what kind of search results view to return. The default is `SEARCH_MESSAGES_VIEW_BASIC`.

}

// Response message for searching messages.
type SearchMessagesResponse struct {
	NextPageToken string `json:"nextPageToken,omitempty\"` // A token that can be used to retrieve the next page. If this field is empty, there are no subsequent pages.

	Results []SearchMessageResult `json:"results,omitempty\"` // The list of search results that matched the query.

}

// A single result item from a space search.
type SearchSpaceResult struct {
	Space Space `json:"space,omitempty\"` // Output only. The matched space.

}

// Response with a list of spaces corresponding to the search spaces request.
type SearchSpacesResponse struct {
	NextPageToken string `json:"nextPageToken,omitempty\"` // A token that can be used to retrieve the next page. If this field is empty, there are no subsequent pages. Only populated when `useAdminAccess` is set to `true`.

	Results []SearchSpaceResult `json:"results,omitempty\"` // Output only. The list of search results that matched the query.

	Spaces []Space `json:"spaces,omitempty\"` // Deprecated: Please use the new `results` field instead. A page of the requested spaces. This field will be populated only when `useAdminAccess` is set to `true` and deprecated in favor of the new `results` field.

	TotalSize int `json:"totalSize,omitempty\"` // The total number of spaces that match the query, across all pages. If the result is over 10,000 spaces, this value is an estimate. Only populated when `useAdminAccess` is set to `true`.

}

// A section contains a collection of widgets that are rendered (vertically) in the order that they are specified. Across all platforms, cards have a narrow fixed width, so there's currently no need for layout properties (for example, float).
type Section struct {
	Header string `json:"header,omitempty\"` // The header of the section. Formatted text is supported. For more information about formatting text, see [Formatting text in Google Chat apps](https://developers.google.com/workspace/chat/format-messages#card-formatting) and [Formatting text in Google Workspace Add-ons](https://developers.google.com/apps-script/add-ons/concepts/widgets#text_formatting).

	Widgets []WidgetMarkup `json:"widgets,omitempty\"` // A section must contain at least one widget.

}

// A user's defined section item. This is used to represent section items, such as spaces, grouped under a section.
type SectionItem struct {
	Name string `json:"name,omitempty\"` // Identifier. The resource name of the section item. Format: `users/{user}/sections/{section}/items/{item}`

	Space string `json:"space,omitempty\"` // Optional. The space resource name. Format: `spaces/{space}`

}

// List of widget autocomplete results.
type SelectionItems struct {
	Items []GoogleAppsCardV1SelectionItem `json:"items,omitempty\"` // An array of the SelectionItem objects.

}

// Request to create a space and add specified users to it.
type SetUpSpaceRequest struct {
	Memberships []Membership `json:"memberships,omitempty\"` // Optional. The Google Chat users or groups to invite to join the space. Omit the calling user, as they are added automatically. The set currently allows up to 49 memberships (in addition to the caller). For human membership, the `Membership.member` field must contain a `user` with `name` populated (format: `users/{user}`) and `type` set to `User.Type.HUMAN`. You can only add human users when setting up a space (adding Chat apps is only supported for direct message setup with the calling app). You can also add members using the user's email as an alias for {user}. For example, the `user.name` can be `users/example@gmail.com`. To invite Gmail users or users from external Google Workspace domains, user's email must be used for `{user}`. For Google group membership, the `Membership.group_member` field must contain a `group` with `name` populated (format `groups/{group}`). You can only add Google groups when setting `Space.spaceType` to `SPACE`. Optional when setting `Space.spaceType` to `SPACE`. Required when setting `Space.spaceType` to `GROUP_CHAT`, along with at least two memberships. Required when setting `Space.spaceType` to `DIRECT_MESSAGE` with a human user, along with exactly one membership. Must be empty when creating a 1:1 conversation between a human and the calling Chat app (when setting `Space.spaceType` to `DIRECT_MESSAGE` and `Space.singleUserBotDm` to `true`).

	RequestId string `json:"requestId,omitempty\"` // Optional. A unique ID for this request. A random UUID is recommended. Specifying a request ID makes the request idempotent, which ensures that multiple identical requests with the same request ID result in only a single space being created. Subsequent requests with the same request ID return the existing space and do not update the space, even if the requested details differ from the current state. To use this field effectively: - Ensure that subsequent requests are identical and use the same authentication credentials as the original request. - If a space was already created with the provided request ID, the request returns that space. Note that the returned space might not be fully populated; the API echoes the space in your request with the system-assigned resource name populated. To retrieve the latest metadata for the space, call `GetSpace`. - Reusing an existing request ID with a different authenticated user results in an error.

	Space Space `json:"space,omitempty\"` // Required. The `Space.spaceType` field is required. To create a space, set `Space.spaceType` to `SPACE` and set `Space.displayName`. If you receive the error message `ALREADY_EXISTS` when setting up a space, try a different `displayName`. An existing space within the Google Workspace organization might already use this display name. To create a group chat, set `Space.spaceType` to `GROUP_CHAT`. Don't set `Space.displayName`. To create a 1:1 conversation between humans, set `Space.spaceType` to `DIRECT_MESSAGE` and set `Space.singleUserBotDm` to `false`. Don't set `Space.displayName` or `Space.spaceDetails`. To create an 1:1 conversation between a human and the calling Chat app, set `Space.spaceType` to `DIRECT_MESSAGE` and `Space.singleUserBotDm` to `true`. Don't set `Space.displayName` or `Space.spaceDetails`. If a `DIRECT_MESSAGE` space already exists, that space is returned instead of creating a new space.

}

// Metadata about a [slash command](https://developers.google.com/workspace/chat/commands) in Google Chat.
type SlashCommand struct {
	CommandId int64 `json:"commandId,omitempty\"` // The ID of the slash command.

}

// Annotation metadata for slash commands (/).
type SlashCommandMetadata struct {
	Bot User `json:"bot,omitempty\"` // The Chat app whose command was invoked.

	CommandId int64 `json:"commandId,omitempty\"` // The command ID of the invoked slash command.

	CommandName string `json:"commandName,omitempty\"` // The name of the invoked slash command.

	TriggersDialog bool `json:"triggersDialog,omitempty\"` // Indicates whether the slash command is for a dialog.

	TypeValue string `json:"type,omitempty\"` // The type of slash command.

}

// A snippet object representing an excerpt from a larger corpus.
type Snippet struct {
	ImagePreview ElementsImage `json:"imagePreview,omitempty\"` // Optional. Image preview of the snippet provided as an input when creating the citation.

	Text string `json:"text,omitempty\"` // Optional. A short plaintext excerpt directly from the corpus that is rendered in the citation hover card or source preview. When footer sources are automatically populated from inline `citations` (because `Elements.cited_sources` is not set), snippets are omitted from the deduplicated footer sources. Does not support markdown format, and must not exceed 1,000 characters.

}

// A space in Google Chat. Spaces are conversations between two or more users or 1:1 messages between a user and a Chat app.
type Space struct {
	AccessSettings AccessSettings `json:"accessSettings,omitempty\"` // Optional. Specifies the [access setting](https://support.google.com/chat/answer/11971020) of the space. Only populated when the `space_type` is `SPACE`.

	AdminInstalled bool `json:"adminInstalled,omitempty\"` // Output only. For direct message (DM) spaces with a Chat app, whether the space was created by a Google Workspace administrator. Administrators can install and set up a direct message with a Chat app on behalf of users in their organization. To support admin install, your Chat app must feature direct messaging.

	CreateTime string `json:"createTime,omitempty\"` // Optional. Immutable. For spaces created in Chat, the time the space was created. This field is output only, except when used in import mode spaces. For import mode spaces, set this field to the historical timestamp at which the space was created in the source in order to preserve the original creation time. Only populated in the output when `spaceType` is `GROUP_CHAT` or `SPACE`.

	Customer string `json:"customer,omitempty\"` // Optional. Immutable. The customer id of the domain of the space. Required only when creating a space with [app authentication](https://developers.google.com/workspace/chat/authenticate-authorize-chat-app) and `SpaceType` is `SPACE`, otherwise should not be set. In the format `customers/{customer}`, where `customer` is the `id` from the [Admin SDK customer resource](https://developers.google.com/admin-sdk/directory/reference/rest/v1/customers). Private apps can also use the `customers/my_customer` alias to create the space in the same Google Workspace organization as the app. This field isn't populated for direct messages (DMs) or when the space is created by non-Google Workspace users.

	DisplayName string `json:"displayName,omitempty\"` // Optional. The space's display name. Required when [creating a space](https://developers.google.com/workspace/chat/api/reference/rest/v1/spaces/create) with a `spaceType` of `SPACE`. If you receive the error message `ALREADY_EXISTS` when creating a space or updating the `displayName`, try a different `displayName`. An existing space within the Google Workspace organization might already use this display name. For direct messages, this field might be empty. Supports up to 128 characters.

	ExternalUserAllowed bool `json:"externalUserAllowed,omitempty\"` // Optional. Immutable. Whether this space permits any Google Chat user as a member. Input when creating a space in a Google Workspace organization. Omit this field when creating spaces in the following conditions: * The authenticated user uses a consumer account (unmanaged user account). By default, a space created by a consumer account permits any Google Chat user. For existing spaces, this field is output only.

	ImportMode bool `json:"importMode,omitempty\"` // Optional. Whether this space is created in `Import Mode` as part of a data migration into Google Workspace. While spaces are being imported, they aren't visible to users until the import is complete. Creating a space in `Import Mode`requires [user authentication](https://developers.google.com/workspace/chat/authenticate-authorize-chat-user).

	ImportModeExpireTime string `json:"importModeExpireTime,omitempty\"` // Output only. The time when the space will be automatically deleted by the system if it remains in import mode. Each space created in import mode must exit this mode before this expire time using `spaces.completeImport`. This field is only populated for spaces that were created with import mode.

	LastActiveTime string `json:"lastActiveTime,omitempty\"` // Output only. Timestamp of the last message in the space.

	MembershipCount MembershipCount `json:"membershipCount,omitempty\"` // Output only. The count of joined memberships grouped by member type. Populated when the `space_type` is `SPACE`, `DIRECT_MESSAGE` or `GROUP_CHAT`.

	Name string `json:"name,omitempty\"` // Identifier. Resource name of the space. Format: `spaces/{space}` Where `{space}` represents the system-assigned ID for the space. You can obtain the space ID by calling the [`spaces.list()`](https://developers.google.com/workspace/chat/api/reference/rest/v1/spaces/list) method or from the space URL. For example, if the space URL is `https://mail.google.com/mail/u/0/#chat/space/AAAAAAAAA`, the space ID is `AAAAAAAAA`.

	PermissionSettings PermissionSettings `json:"permissionSettings,omitempty\"` // Optional. Space permission settings for existing spaces. Input for updating exact space permission settings, where existing permission settings are replaced. Output lists current permission settings. Reading and updating permission settings supports: - [App authentication](https://developers.google.com/workspace/chat/authenticate-authorize-chat-app) with [administrator approval](https://support.google.com/a?p=chat-app-auth) with the `chat.app.spaces` scope. Only populated and settable when the Chat app created the space. - [User authentication](https://developers.google.com/workspace/chat/authenticate-authorize-chat-user)

	PredefinedPermissionSettings string `json:"predefinedPermissionSettings,omitempty\"` // Optional. Input only. Predefined space permission settings, input only when creating a space. If the field is not set, a collaboration space is created. After you create the space, settings are populated in the `PermissionSettings` field. Setting predefined permission settings supports: - [App authentication](https://developers.google.com/workspace/chat/authenticate-authorize-chat-app) with [administrator approval](https://support.google.com/a?p=chat-app-auth) with the `chat.app.spaces` or `chat.app.spaces.create` scopes. - [User authentication](https://developers.google.com/workspace/chat/authenticate-authorize-chat-user)

	SessionEnableTime string `json:"sessionEnableTime,omitempty\"` // Output only. Timestamp at which the space's session support status becomes supported. Unset if the space does not have session support enabled.

	SessionState string `json:"sessionState,omitempty\"` // Output only. Session state of the space.

	SingleUserBotDm bool `json:"singleUserBotDm,omitempty\"` // Optional. Whether the space is a DM between a Chat app and a single human.

	SpaceDetails SpaceDetails `json:"spaceDetails,omitempty\"` // Optional. Details about the space including description, rules, and avatar.

	SpaceHistoryState string `json:"spaceHistoryState,omitempty\"` // Optional. The message history state for messages and threads in this space.

	SpaceThreadingState string `json:"spaceThreadingState,omitempty\"` // Output only. The threading state in the Chat space.

	SpaceType string `json:"spaceType,omitempty\"` // Optional. The type of space. Required when creating a space or updating the space type of a space. Output only for other usage.

	SpaceUri string `json:"spaceUri,omitempty\"` // Output only. The URI for a user to access the space.

	Threaded bool `json:"threaded,omitempty\"` // Output only. Deprecated: Use `spaceThreadingState` instead. Whether messages are threaded in this space.

	TypeValue string `json:"type,omitempty\"` // Output only. Deprecated: Use `space_type` instead. The type of a space.

}

// Event payload for multiple updates to a space. Event type: `google.workspace.chat.space.v1.batchUpdated`
type SpaceBatchUpdatedEventData struct {
	Spaces []SpaceUpdatedEventData `json:"spaces,omitempty\"` // A list of updated spaces.

}

// A data source that populates Google Chat spaces as selection items for a multiselect menu. Only populates spaces that the user is a member of. [Google Chat apps](https://developers.google.com/workspace/chat):
type SpaceDataSource struct {
	DefaultToCurrentSpace bool `json:"defaultToCurrentSpace,omitempty\"` // If set to `true`, the multiselect menu selects the current Google Chat space as an item by default.

}

// Details about the space including description, rules, and avatar.
type SpaceDetails struct {
	Avatar Avatar `json:"avatar,omitempty\"` // Optional. An avatar that displays next to the space's display name. Only supported for spaces where `spaceType` is `SPACE`. When unset, Google Chat displays a default monogram. Only Unicode emojis are supported; custom emoji avatars aren't supported.

	Description string `json:"description,omitempty\"` // Optional. A description of the space. For example, describe the space's discussion topic, functional purpose, or participants. Supports up to 4,096 characters.

	Guidelines string `json:"guidelines,omitempty\"` // Optional. The space's rules, expectations, and etiquette. Supports up to 5,000 characters.

}

// An event that represents a change or activity in a Google Chat space. To learn more, see [Work with events from Google Chat](https://developers.google.com/workspace/chat/events-overview).
type SpaceEvent struct {
	EventTime string `json:"eventTime,omitempty\"` // Time when the event occurred.

	EventType string `json:"eventType,omitempty\"` // Type of space event. Each event type has a batch version, which represents multiple instances of the event type that occur in a short period of time. For `spaceEvents.list()` requests, omit batch event types in your query filter. By default, the server returns both event type and its batch version. Supported event types for [messages](https://developers.google.com/workspace/chat/api/reference/rest/v1/spaces.messages): * New message: `google.workspace.chat.message.v1.created` * Updated message: `google.workspace.chat.message.v1.updated` * Deleted message: `google.workspace.chat.message.v1.deleted` * Multiple new messages: `google.workspace.chat.message.v1.batchCreated` * Multiple updated messages: `google.workspace.chat.message.v1.batchUpdated` * Multiple deleted messages: `google.workspace.chat.message.v1.batchDeleted` Supported event types for [memberships](https://developers.google.com/workspace/chat/api/reference/rest/v1/spaces.members): * New membership: `google.workspace.chat.membership.v1.created` * Updated membership: `google.workspace.chat.membership.v1.updated` * Deleted membership: `google.workspace.chat.membership.v1.deleted` * Multiple new memberships: `google.workspace.chat.membership.v1.batchCreated` * Multiple updated memberships: `google.workspace.chat.membership.v1.batchUpdated` * Multiple deleted memberships: `google.workspace.chat.membership.v1.batchDeleted` Supported event types for [reactions](https://developers.google.com/workspace/chat/api/reference/rest/v1/spaces.messages.reactions): * New reaction: `google.workspace.chat.reaction.v1.created` * Deleted reaction: `google.workspace.chat.reaction.v1.deleted` * Multiple new reactions: `google.workspace.chat.reaction.v1.batchCreated` * Multiple deleted reactions: `google.workspace.chat.reaction.v1.batchDeleted` Supported event types about the [space](https://developers.google.com/workspace/chat/api/reference/rest/v1/spaces): * Updated space: `google.workspace.chat.space.v1.updated` * Multiple space updates: `google.workspace.chat.space.v1.batchUpdated`

	MembershipBatchCreatedEventData MembershipBatchCreatedEventData `json:"membershipBatchCreatedEventData,omitempty\"` // Event payload for multiple new memberships. Event type: `google.workspace.chat.membership.v1.batchCreated`

	MembershipBatchDeletedEventData MembershipBatchDeletedEventData `json:"membershipBatchDeletedEventData,omitempty\"` // Event payload for multiple deleted memberships. Event type: `google.workspace.chat.membership.v1.batchDeleted`

	MembershipBatchUpdatedEventData MembershipBatchUpdatedEventData `json:"membershipBatchUpdatedEventData,omitempty\"` // Event payload for multiple updated memberships. Event type: `google.workspace.chat.membership.v1.batchUpdated`

	MembershipCreatedEventData MembershipCreatedEventData `json:"membershipCreatedEventData,omitempty\"` // Event payload for a new membership. Event type: `google.workspace.chat.membership.v1.created`

	MembershipDeletedEventData MembershipDeletedEventData `json:"membershipDeletedEventData,omitempty\"` // Event payload for a deleted membership. Event type: `google.workspace.chat.membership.v1.deleted`

	MembershipUpdatedEventData MembershipUpdatedEventData `json:"membershipUpdatedEventData,omitempty\"` // Event payload for an updated membership. Event type: `google.workspace.chat.membership.v1.updated`

	MessageBatchCreatedEventData MessageBatchCreatedEventData `json:"messageBatchCreatedEventData,omitempty\"` // Event payload for multiple new messages. Event type: `google.workspace.chat.message.v1.batchCreated`

	MessageBatchDeletedEventData MessageBatchDeletedEventData `json:"messageBatchDeletedEventData,omitempty\"` // Event payload for multiple deleted messages. Event type: `google.workspace.chat.message.v1.batchDeleted`

	MessageBatchUpdatedEventData MessageBatchUpdatedEventData `json:"messageBatchUpdatedEventData,omitempty\"` // Event payload for multiple updated messages. Event type: `google.workspace.chat.message.v1.batchUpdated`

	MessageCreatedEventData MessageCreatedEventData `json:"messageCreatedEventData,omitempty\"` // Event payload for a new message. Event type: `google.workspace.chat.message.v1.created`

	MessageDeletedEventData MessageDeletedEventData `json:"messageDeletedEventData,omitempty\"` // Event payload for a deleted message. Event type: `google.workspace.chat.message.v1.deleted`

	MessageUpdatedEventData MessageUpdatedEventData `json:"messageUpdatedEventData,omitempty\"` // Event payload for an updated message. Event type: `google.workspace.chat.message.v1.updated`

	Name string `json:"name,omitempty\"` // Resource name of the space event. Format: `spaces/{space}/spaceEvents/{spaceEvent}`

	ReactionBatchCreatedEventData ReactionBatchCreatedEventData `json:"reactionBatchCreatedEventData,omitempty\"` // Event payload for multiple new reactions. Event type: `google.workspace.chat.reaction.v1.batchCreated`

	ReactionBatchDeletedEventData ReactionBatchDeletedEventData `json:"reactionBatchDeletedEventData,omitempty\"` // Event payload for multiple deleted reactions. Event type: `google.workspace.chat.reaction.v1.batchDeleted`

	ReactionCreatedEventData ReactionCreatedEventData `json:"reactionCreatedEventData,omitempty\"` // Event payload for a new reaction. Event type: `google.workspace.chat.reaction.v1.created`

	ReactionDeletedEventData ReactionDeletedEventData `json:"reactionDeletedEventData,omitempty\"` // Event payload for a deleted reaction. Event type: `google.workspace.chat.reaction.v1.deleted`

	SpaceBatchUpdatedEventData SpaceBatchUpdatedEventData `json:"spaceBatchUpdatedEventData,omitempty\"` // Event payload for multiple updates to a space. Event type: `google.workspace.chat.space.v1.batchUpdated`

	SpaceUpdatedEventData SpaceUpdatedEventData `json:"spaceUpdatedEventData,omitempty\"` // Event payload for a space update. Event type: `google.workspace.chat.space.v1.updated`

}

// The notification setting of a user in a space.
type SpaceNotificationSetting struct {
	MuteSetting string `json:"muteSetting,omitempty\"` // The space notification mute setting.

	Name string `json:"name,omitempty\"` // Identifier. The resource name of the space notification setting. Format: `users/{user}/spaces/{space}/spaceNotificationSetting`.

	NotificationSetting string `json:"notificationSetting,omitempty\"` // The notification setting.

}

// A user's read state within a space, used to identify read and unread messages.
type SpaceReadState struct {
	LastReadTime string `json:"lastReadTime,omitempty\"` // Optional. The time when the user's space read state was updated. Usually this corresponds with either the timestamp of the last read message, or a timestamp specified by the user to mark the last read position in a space.

	Name string `json:"name,omitempty\"` // Resource name of the space read state. Format: `users/{user}/spaces/{space}/spaceReadState`

}

// Event payload for an updated space. Event type: `google.workspace.chat.space.v1.updated`
type SpaceUpdatedEventData struct {
	Space Space `json:"space,omitempty\"` // The updated space.

}

// The `Status` type defines a logical error model that is suitable for different programming environments, including REST APIs and RPC APIs. It is used by [gRPC](https://github.com/grpc). Each `Status` message contains three pieces of data: error code, error message, and error details. You can find out more about this error model and how to work with it in the [API Design Guide](https://cloud.google.com/apis/design/errors).
type Status struct {
	Code int `json:"code,omitempty\"` // The status code, which should be an enum value of google.rpc.Code.

	Details []map[string]interface{} `json:"details,omitempty\"` // A list of messages that carry the error details. There is a common set of message types for APIs to use.

	Message string `json:"message,omitempty\"` // A developer-facing error message, which should be in English. Any user-facing error message should be localized and sent in the google.rpc.Status.details field, or localized by the client.

}

// An individual step entry performed by a Chat app while generating a message.
type Step struct {
	Description string `json:"description,omitempty\"` // Optional. Plain-text description of the step.

	Title string `json:"title,omitempty\"` // Required. Plain-text title of the step.

}

// The set of items associated with a Chat message that identify how the message was generated. A Chat app can use steps to display reasoning, tool calls, or progress associated with generating a message.
type Steps struct {
	Steps []Step `json:"steps,omitempty\"` // Required. The list of steps. A message can contain up to 1,000 steps. The combined length of the `title` and `description` of all steps can't exceed 16,000 characters. If the steps exceed this limit, Chat keeps only the most recent steps that fit within the limit and drops the older steps.

}

// A chunk of content within a stream message.
type StreamContentChunk struct {
	AccessoryWidget AccessoryWidget `json:"accessoryWidget,omitempty\"` // Optional. An interactive widget that appears at the bottom of a message. Only supported when committing a stream message; ignored otherwise. For details, see [Add interactive widgets at the bottom of a message](https://developers.google.com/workspace/chat/create-messages#add-accessory-widgets).

	Card CardWithId `json:"card,omitempty\"` // Optional. A [card](https://developers.google.com/workspace/chat/api/reference/rest/v1/cards). Only supported when committing a stream message; ignored otherwise. To learn how to create a message that contains cards, see [Send a message](https://developers.google.com/workspace/chat/create-messages). [Card builder](https://addons.gsuite.google.com/uikit/builder)

	Citation Citation `json:"citation,omitempty\"` // Optional. An inline citation referenced within the message text (via `` tags) that renders as an interactive hover card. Only supported when the stream message's `markup_syntax` is set to `MARKUP_SYNTAX_MARKDOWN`. If a citation with a duplicate `id` is provided, it overwrites the existing citation with the same `id`.

	CitedSource CitedSource `json:"citedSource,omitempty\"` // Optional. A source to be displayed under the message as a footer link. Only supported when committing a stream message; ignored otherwise.

	Step Step `json:"step,omitempty\"` // Optional. A step that the Chat app performed while generating the response, such as a reasoning step or tool call.

	Text string `json:"text,omitempty\"` // Optional. Text content of the stream message. Concatenated across append requests and replaced when `stream_content_chunks` is included in an update request. Supports Markdown formatting when `markup_syntax` is set to `MARKUP_SYNTAX_MARKDOWN`.

}

// A streaming message in a Google Chat space. Stream messages let Chat apps display incremental progress updates, steps, citations, and text chunks before committing a finalized message.
type StreamMessage struct {
	MarkupSyntax string `json:"markupSyntax,omitempty\"` // Optional. Specifies how the server interprets the stream content chunks.

	Name string `json:"name,omitempty\"` // Identifier. Resource name of the stream message. Format: `spaces/{space}/streamMessages/{stream_message}`

	NextChunkToken string `json:"nextChunkToken,omitempty\"` // Optional. Token returned by the server for sequencing subsequent stream requests. Pass this token as `chunk_token` when appending or committing content, or populate `next_chunk_token` when updating the stream message.

	ProgressText string `json:"progressText,omitempty\"` // Required. Plain-text progress status displayed for the active stream message. Maximum length is 250 characters. Must be non-empty when creating a stream message or when included in `update_mask` during an update.

	ReferencedMessage string `json:"referencedMessage,omitempty\"` // Resource name of the message that the stream message is referencing, such as the user message that invoked the Chat app. Must belong to the same space and be accessible to the Chat app. The space must have threading enabled. Format: `spaces/{space}/messages/{message}`

	StreamContentChunks []StreamContentChunk `json:"streamContentChunks,omitempty\"` // Optional. Input only. A list of chunks that define the content of the stream message.

}

// Input parameter for regular widgets. For single-valued widgets, it is a single value list. For multi-valued widgets, such as checkbox, all the values are presented.
type StringInputs struct {
	Value []string `json:"value,omitempty\"` // An list of strings entered by the user.

}

// Metadata about a system command that is triggered by the user.
type SystemCommandMetadata struct {
	CancelStream CancelStream `json:"cancelStream,omitempty\"` // Command for cancelling an active stream message.

}

// A button with text and `onclick` action.
type TextButton struct {
	OnClick OnClick `json:"onClick,omitempty\"` // The `onclick` action of the button.

	Text string `json:"text,omitempty\"` // The text of the button.

}

// A paragraph of text. Formatted text supported. For more information about formatting text, see [Formatting text in Google Chat apps](https://developers.google.com/workspace/chat/format-messages#card-formatting) and [Formatting text in Google Workspace Add-ons](https://developers.google.com/apps-script/add-ons/concepts/widgets#text_formatting).
type TextParagraph struct {
	Text string `json:"text,omitempty\"`
}

// A thread in a Google Chat space. For example usage, see [Start or reply to a message thread](https://developers.google.com/workspace/chat/create-messages#create-message-thread). If you specify a thread when creating a message, you can set the [`messageReplyOption`](https://developers.google.com/workspace/chat/api/reference/rest/v1/spaces.messages/create#messagereplyoption) field to determine what happens if no matching thread is found.
type Thread struct {
	Name string `json:"name,omitempty\"` // Identifier. Resource name of the thread. Example: `spaces/{space}/threads/{thread}`

	ThreadKey string `json:"threadKey,omitempty\"` // Optional. Input for creating or updating a thread. Otherwise, output only. ID for the thread. Supports up to 4000 characters. This ID is unique to the Chat app that sets it. For example, if multiple Chat apps create a message using the same thread key, the messages are posted in different threads. To reply in a thread created by a person or another Chat app, specify the thread `name` field instead.

	ThreadMetadata ThreadMetadata `json:"threadMetadata,omitempty\"` // Optional. Thread metadata for rendering and managing this thread as a session. For details, see [Organize conversations into sessions](https://developers.google.com/workspace/chat/sessions).

}

// Thread metadata used to render and manage a session in Google Chat. Only applicable to agentic features enabled apps.
type ThreadMetadata struct {
	Icon GoogleChatV1Icon `json:"icon,omitempty\"` // Optional. Icon of the thread. An icon displayed next to the session title. Only material icons are supported. If not specified, it defaults to the [Notes](https://fonts.google.com/icons?selected=Material+Symbols+Outlined:notes) Material Icon.

	Title string `json:"title,omitempty\"` // Optional. Title of the thread. A title describing the session's topic. The maximum length is 1024 characters. If not specified, it defaults to the first message in the session.

}

// A user's read state within a thread, used to identify read and unread messages.
type ThreadReadState struct {
	LastReadTime string `json:"lastReadTime,omitempty\"` // The time when the user's thread read state was updated. Usually this corresponds with the timestamp of the last read message in a thread.

	Name string `json:"name,omitempty\"` // Resource name of the thread read state. Format: `users/{user}/spaces/{space}/threads/{thread}/threadReadState`

}

// Time input values.
type TimeInput struct {
	Hours int `json:"hours,omitempty\"` // The hour on a 24-hour clock.

	Minutes int `json:"minutes,omitempty\"` // The number of minutes past the hour. Valid values are 0 to 59.

}

// The timezone ID and offset from Coordinated Universal Time (UTC). Only supported for the event types [`CARD_CLICKED`](https://developers.google.com/chat/api/reference/rest/v1/EventType#ENUM_VALUES.CARD_CLICKED) and [`SUBMIT_DIALOG`](https://developers.google.com/chat/api/reference/rest/v1/DialogEventType#ENUM_VALUES.SUBMIT_DIALOG).
type TimeZone struct {
	Id string `json:"id,omitempty\"` // The [IANA TZ](https://www.iana.org/time-zones) time zone database code, such as "America/Toronto".

	Offset int `json:"offset,omitempty\"` // The user timezone offset, in milliseconds, from Coordinated Universal Time (UTC).

}

// For `selectionInput` widgets, returns autocomplete suggestions for a multiselect menu.
type UpdatedWidget struct {
	Suggestions SelectionItems `json:"suggestions,omitempty\"` // List of widget autocomplete results

	Widget string `json:"widget,omitempty\"` // The ID of the updated widget. The ID must match the one for the widget that triggered the update request.

}

// Request to upload an attachment.
type UploadAttachmentRequest struct {
	Filename string `json:"filename,omitempty\"` // Required. The filename of the attachment, including the file extension.

}

// Response of uploading an attachment.
type UploadAttachmentResponse struct {
	AttachmentDataRef AttachmentDataRef `json:"attachmentDataRef,omitempty\"` // Reference to the uploaded attachment.

}

// A user in Google Chat. When returned as an output from a request, if your Chat app [authenticates as a user](https://developers.google.com/workspace/chat/authenticate-authorize-chat-user), the output for a `User` resource (such as in the Messages and Memberships APIs) only populates the `name` and `type` fields for both internal and external users, unless they are members of the space or have prior affinity with the calling user.
type User struct {
	AvatarUrl string `json:"avatarUrl,omitempty\"` // Output only. The user's avatar image URL. When calling the Messages and Memberships APIs with [user authentication](https://developers.google.com/workspace/chat/authenticate-authorize-chat-user), this field is populated for both internal and external users for the `sender` of a message, users within `annotations` (such as user mentions), and within `Membership` resources, provided the user is a member of the space or has prior affinity with the calling user.

	DisplayName string `json:"displayName,omitempty\"` // Output only. The user's display name. Populated for both app authentication and user authentication. This field is always populated for requests made with [app authentication](https://developers.google.com/workspace/chat/authenticate-authorize-chat-app). When calling the Messages and Memberships APIs with [user authentication](https://developers.google.com/workspace/chat/authenticate-authorize-chat-user), this field is populated for both internal and external users for the `sender` of a message, users within `annotations` (such as user mentions), and within `Membership` resources, provided the user is a member of the space or has prior affinity with the calling user.

	DomainId string `json:"domainId,omitempty\"` // Unique, opaque identifier of the user's Google Workspace domain, rather than a human-readable domain name such as `example.com`. This field is populated only for non-anonymous human Google Workspace users. It's empty in gRPC and omitted in JSON for Chat apps, personal Google Accounts, and anonymous users.

	Email string `json:"email,omitempty\"` // Output only. The user's email address. When calling the Messages and Memberships APIs with [user authentication](https://developers.google.com/workspace/chat/authenticate-authorize-chat-user), this field is populated for both internal and external users for the `sender` of a message, users within `annotations` (such as user mentions), and within `Membership` resources, provided the user is a member of the space or has prior affinity with the calling user.

	IsAnonymous bool `json:"isAnonymous,omitempty\"` // Output only. When `true`, the user is deleted or their profile is not visible, such as when a user is mentioned in a space without being a member and without prior affinity with the calling user.

	Name string `json:"name,omitempty\"` // Resource name for a Google Chat user. Format: `users/{user}`. `users/app` can be used as an alias for the calling app bot user. For human users, `{user}` is the same user identifier as: - the `id` for the [Person](https://developers.google.com/people/api/rest/v1/people) in the People API. For example, `users/123456789` in Chat API represents the same person as the `123456789` Person profile ID in People API. - the `id` for a [user](https://developers.google.com/admin-sdk/directory/reference/rest/v1/users) in the Admin SDK Directory API. - the user's email address can be used as an alias for `{user}` in API requests. For example, if the People API Person profile ID for `user@example.com` is `123456789`, you can use `users/user@example.com` as an alias to reference `users/123456789`. Only the canonical resource name (for example `users/123456789`) will be returned from the API.

	TypeValue string `json:"type,omitempty\"` // User type.

}

// Annotation metadata for user mentions (@).
type UserMentionMetadata struct {
	TypeValue string `json:"type,omitempty\"` // The type of user mention.

	User User `json:"user,omitempty\"` // The user mentioned.

}

// A widget is a UI element that presents text and images.
type WidgetMarkup struct {
	Buttons []Button `json:"buttons,omitempty\"` // A list of buttons. Buttons is also `oneof data` and only one of these fields should be set.

	Image Image `json:"image,omitempty\"` // Display an image in this widget.

	KeyValue KeyValue `json:"keyValue,omitempty\"` // Display a key value item in this widget.

	TextParagraph TextParagraph `json:"textParagraph,omitempty\"` // Display a text paragraph in this widget.

}

// * Only supported by Google Workspace Workflow, but not Google Chat apps or Google Workspace add-ons. In a `TextInput` or `SelectionInput` widget with MULTI_SELECT type or a `DateTimePicker`, provide data source from Google.
type WorkflowDataSourceMarkup struct {
	IncludeVariables bool `json:"includeVariables,omitempty\"` // Whether to include variables from the previous step in the data source.

	TypeValue string `json:"type,omitempty\"` // The type of data source.

}

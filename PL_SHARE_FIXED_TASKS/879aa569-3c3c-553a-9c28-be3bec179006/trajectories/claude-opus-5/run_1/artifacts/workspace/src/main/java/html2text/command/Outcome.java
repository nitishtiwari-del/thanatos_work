// SPDX-License-Identifier: MIT
// Copyright (c) 2016 Chris Emerson (github.com/jugglerchris/rust-html2text)
package html2text.command;

/**
 * The response to one request.
 *
 * @param value the response value
 * @param success whether the request succeeded
 */
record Outcome(Json value, boolean success) {
}

import type { GoError } from "@gotots/runtime/interface-value.js";
import { GoString } from "@gotots/runtime/string-value.js";
import type { bool, gostring } from "@gotots/gostdlib/internal/scalars.js";

import { GoPanic } from "@gotots/runtime/panic.js";
import { decode, encode, escapedComponent, EscapeMode, escapePathSegment, escapeQuery, escapeUserPassword } from "../internal/portable/url/escape.js";
import {
  parseURL,
  type ParsedURL,
  type ParsedUserinfo,
} from "../internal/portable/url/parse.js";
import { ProviderError } from "../internal/runtime/error.js";

export class Userinfo {
  constructor(
    readonly username: gostring,
    readonly password: gostring,
    readonly passwordPresent: bool,
  ) {}

  static String(receiver: Userinfo | undefined): gostring {
    if (receiver === undefined) {
      return GoString.empty;
    }
    const name = escapeUserPassword(receiver.username);
    return receiver.passwordPresent
      ? GoString.fromText(name.text() + ":" + escapeUserPassword(receiver.password).text())
      : name;
  }
}

export class URL {
  Scheme: gostring = GoString.empty;
  Opaque: gostring = GoString.empty;
  User: Userinfo | undefined;
  Host: gostring = GoString.empty;
  Path: gostring = GoString.empty;
  Fragment: gostring = GoString.empty;
  RawQuery: gostring = GoString.empty;
  RawPath: gostring = GoString.empty;
  RawFragment: gostring = GoString.empty;
  ForceQuery: bool = false;
  OmitHost: bool = false;

  static String(receiver: URL | undefined): gostring {
    const url = receiver ?? GoPanic.raiseRuntime("invalid memory address or nil pointer dereference");
    let result = url.Scheme.text() ? url.Scheme.text() + ":" : "";
    if (url.Opaque.text()) {
      result += url.Opaque.text();
    } else {
      const host = url.Host.text();
      const omit = url.OmitHost && !host && !url.User;
      if (!omit && (result || host || url.User)) {
        if (host || url.Path.text() || url.User) {
          result += "//";
        }
        if (url.User) {
          result += Userinfo.String(url.User).text() + "@";
        }
        result += encode(url.Host, EscapeMode.Host).text();
      }
      let path = escapedComponent(url.RawPath, url.Path, EscapeMode.Path).text();
      if (omit && path.startsWith("//")) {
        result += "%2F";
        path = path.slice(1);
      }
      if (path && !path.startsWith("/") && host) {
        result += "/";
      }
      if (!result && /^[^/]*:/u.test(path)) {
        result += "./";
      }
      result += path;
    }
    if (url.ForceQuery || url.RawQuery.text()) {
      result += "?" + url.RawQuery.text();
    }
    if (url.Fragment.text()) {
      result += "#" + escapedComponent(url.RawFragment, url.Fragment, EscapeMode.Fragment).text();
    }
    return GoString.fromText(result);
  }
}

function materializeUserinfo(source: ParsedUserinfo | undefined): Userinfo | undefined {
  return source === undefined
    ? undefined
    : new Userinfo(source.username, source.password, source.passwordPresent);
}

function materializeURL(source: ParsedURL): URL {
  const result = new URL();
  result.Scheme = source.Scheme;
  result.Opaque = source.Opaque;
  result.User = materializeUserinfo(source.User);
  result.Host = source.Host;
  result.Path = source.Path;
  result.Fragment = source.Fragment;
  result.RawQuery = source.RawQuery;
  result.RawPath = source.RawPath;
  result.RawFragment = source.RawFragment;
  result.ForceQuery = source.ForceQuery;
  result.OmitHost = source.OmitHost;
  return result;
}

export function Parse(rawURL: gostring): [URL | undefined, GoError | undefined] {
  try {
    return [materializeURL(parseURL(rawURL)), undefined];
  } catch (failure) {
    if (failure instanceof URIError) {
      return [undefined, ProviderError.fromText(`parse ${JSON.stringify(rawURL.text())}: ${failure.message}`)];
    }
    throw failure;
  }
}

export function PathUnescape(value: gostring): [gostring, GoError | undefined] {
  try {
    return [decode(value, EscapeMode.PathSegment), undefined];
  } catch (failure) {
    if (failure instanceof URIError) {
      return [GoString.empty, ProviderError.fromText(failure.message)];
    }
    throw failure;
  }
}

export function PathEscape(s: gostring): gostring {
  return escapePathSegment(s);
}

export function QueryEscape(s: gostring): gostring {
  return escapeQuery(s);
}

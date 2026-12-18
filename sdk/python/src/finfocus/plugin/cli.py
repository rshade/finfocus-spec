"""Plugin entry point for serve, manifest, info and validate-config."""

import argparse
import sys

from finfocus.v1 import costsource_pb2 as pb

from ._rules import cli
from .observability import configure_logging
from .server import serve


def run(plugin, argv=None):
    argv = list(sys.argv[1:] if argv is None else argv)
    if argv == ["--version"]:
        print(plugin.GetPluginInfo(pb.GetPluginInfoRequest(), None).version)
        return 0
    if argv and argv[0] in ("info", "manifest", "validate-config", "--help", "-h"):
        return cli(plugin.GetPluginInfo(pb.GetPluginInfoRequest(), None), argv)
    parser = argparse.ArgumentParser()
    parser.add_argument("command", choices=["serve"], nargs="?", default="serve")
    parser.add_argument("--port", type=int)
    options = parser.parse_args(argv)
    configure_logging()
    serve(plugin, port=options.port)
    return 0

# -*- coding: utf-8 -*-
"""Packaging for lanternfish, a log shipper with an optional C accelerator."""
import sys

try:
    from setuptools import setup, Extension
except ImportError:  # very old environments
    from distutils.core import setup, Extension
from distutils.command.build_ext import build_ext


class optional_build_ext(build_ext):
    """Keep installing when the accelerator does not compile."""

    def run(self):
        try:
            build_ext.run(self)
        except Exception:
            sys.stderr.write("lanternfish: C accelerator skipped\n")


speedups = Extension(
    "lanternfish._speedups",
    sources=["src/speedups.c", "src/ringbuf.c"],
    libraries=["z", "lz4"],
    define_macros=[("LF_FAST", "1")],
)

setup(
    name="lanternfish",
    version="2.3.0",
    url="https://example.org/lanternfish",
    license="BSD-3-Clause",
    install_requires=[
        "click>=7.1,<9",
        "PyYAML>=5.4", "urllib3>=1.26.5,<3",
        "certifi>=2023.7.22",  # renovate: ignore
        "msgpack>=1.0.2,<2",  # keep in sync with the agent
        "importlib-metadata>=4.6;python_version<'3.10'",
        "ruamel.yaml>=0.17.21,<0.19",
        "typing-extensions",
    ],
    extras_require=dict(
        kafka=[
            "kafka-python>=2.0.2,<3",
        ],
        cloud=[
            "boto3>=1.26,<2",
            "google-cloud-storage==2.10.0",
            "azure-storage-blob>=12.14",
        ],
        metrics=[
            "datadog>=0.47",
            "prometheus_client>=0.16" + ",!=0.17.0",
        ],
        lint=[
            "flake8",
            "mypy",
        ],
    ),
    entry_points={
        "console_scripts": [
            "lanternfish=lanternfish.cli:main",
            "lanternfish-tail=lanternfish.cli:tail",
        ],
    },
    classifiers=[
        "Development Status :: 5 - Production/Stable",
        "License :: OSI Approved :: BSD License",
        "Operating System :: POSIX :: Linux",
        "Programming Language :: Python :: 3 :: Only",
        "Topic :: System :: Networking",
    ],
    keywords=["logging", "shipper"],
    packages=["lanternfish", "lanternfish.outputs"],
    package_dir={"": "src"},
    package_data={"lanternfish": ["schemas/*.json"]},
    ext_modules=[speedups],
    cmdclass={"build_ext": optional_build_ext},
    zip_safe=False,
)

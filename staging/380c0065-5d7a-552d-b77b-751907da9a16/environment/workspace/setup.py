from setuptools import setup, find_packages

setup(
    name="pgchain",
    version="1.4.0",
    packages=find_packages(include=["pgchain", "pgchain.*"]),
    python_requires=">=3.7",
    entry_points={"console_scripts": ["pgchain=pgchain.cli:main"]},
)

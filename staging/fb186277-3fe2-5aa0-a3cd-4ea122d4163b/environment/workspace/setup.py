from setuptools import setup, find_packages

setup(
    name="apireplay",
    version="1.4.0",
    packages=find_packages(include=["apireplay", "apireplay.*"]),
    python_requires=">=3.11",
    entry_points={"console_scripts": ["apireplay=apireplay.cli:main"]},
)

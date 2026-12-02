from setuptools import setup, find_packages

setup(
    name="procstat",
    version="1.2.0",
    packages=find_packages(include=["procstat", "procstat.*"]),
    python_requires=">=3.11",
    entry_points={"console_scripts": ["procstat=procstat.cli:main"]},
)

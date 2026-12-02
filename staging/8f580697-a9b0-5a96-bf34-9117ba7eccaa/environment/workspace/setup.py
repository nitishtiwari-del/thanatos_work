from setuptools import setup, find_packages

setup(
    name="dotplan",
    version="1.4.0",
    packages=find_packages(include=["dotplan", "dotplan.*"]),
    python_requires=">=3.11",
    entry_points={"console_scripts": ["dotplan=dotplan.cli:main"]},
)

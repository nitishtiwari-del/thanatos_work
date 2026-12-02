from setuptools import setup, find_packages

setup(
    name="agatechain",
    version="1.6.3",
    packages=find_packages(include=["agatechain", "agatechain.*"]),
    python_requires=">=3.6",
    entry_points={"console_scripts": ["agatechain=agatechain.cli:main"]},
)

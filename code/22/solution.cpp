#include <algorithm>
#include <fstream>
#include <iomanip>
#include <iostream>
#include <sstream>
#include <string>
#include <vector>
using namespace std;

int nameValue(const string &name) {
    int value = 0;
    for (char letter : name)
        value += letter - 'A' + 1;
    return value;
}

int main() {
    ifstream input("in");
    if (!input)
        input.open("code/22/in");
    if (!input)
        return 1;

    // The original file uses quoted, comma-separated names. The local file has one per line.
    vector<string> names;
    string line, name;
    while (getline(input, line)) {
        replace(line.begin(), line.end(), ',', ' ');
        istringstream row(line);
        while (row >> quoted(name))
            names.push_back(name);
    }
    sort(names.begin(), names.end());

    long long total = 0;
    for (size_t i = 0; i < names.size(); ++i)
        total += (i + 1) * nameValue(names[i]);
    cout << total << '\n';
    return 0;
}

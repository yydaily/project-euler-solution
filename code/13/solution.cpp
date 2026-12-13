#include <fstream>
#include <iostream>
#include <string>
using namespace std;

int main() {
    ifstream input("in");
    if (!input)
        input.open("code/13/in");

    const int digits = 50;
    int columns[digits] = {};
    for (int row = 0; row < 100; ++row) {
        string number;
        if (!(input >> number) || number.size() != digits)
            return 1;
        for (int i = 0; i < digits; ++i)
            columns[i] += number[i] - '0';
    }

    // Carry right to left. The first column keeps all remaining digits.
    for (int i = digits - 1; i > 0; --i) {
        columns[i - 1] += columns[i] / 10;
        columns[i] %= 10;
    }

    string total;
    for (int column : columns)
        total += to_string(column);
    cout << total.substr(0, 10) << '\n';
    return 0;
}

#include <algorithm>
#include <cmath>
#include <fstream>
#include <iostream>
#include <sstream>
#include <string>

int main() {
    std::ifstream input("in");
    if (!input)
        input.open("code/99/in");

    double best = -1;
    int line = 0, answer = 0;
    std::string row;
    while (std::getline(input, row)) {
        ++line;
        std::replace(row.begin(), row.end(), ',', ' ');
        std::istringstream pair(row);
        int base, exponent;
        if (!(pair >> base >> exponent))
            return 1;
        double score = exponent * std::log(base);
        if (score > best) {
            best = score;
            answer = line;
        }
    }
    if (!answer)
        return 1;
    std::cout << answer << '\n';
}

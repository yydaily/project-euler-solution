#include <algorithm>
#include <fstream>
#include <iostream>
#include <sstream>
#include <string>
#include <vector>

int main() {
    std::ifstream input("in");
    if (!input)
        input.open("code/81/in");

    std::vector<long long> best;
    std::string line;
    while (std::getline(input, line)) {
        std::istringstream row(line);
        long long cost;
        std::size_t col = 0;
        bool first = best.empty();
        while (row >> cost) {
            if (first)
                best.push_back(cost + (col ? best.back() : 0));
            else {
                if (col >= best.size())
                    return 1;
                // best[col] is above us, best[col - 1] is already on this row.
                if (col > 0)
                    best[col] = std::min(best[col], best[col - 1]);
                best[col] += cost;
            }
            ++col;
        }
        if (col != best.size())
            return 1;
    }
    if (best.empty())
        return 1;
    std::cout << best.back() << '\n';
}

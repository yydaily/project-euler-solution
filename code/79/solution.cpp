#include <fstream>
#include <iostream>
#include <map>
#include <set>
#include <string>

int main() {
    std::ifstream input("keylog.txt");
    if (!input)
        input.open("code/79/keylog.txt");

    std::map<char, std::set<char>> before;
    std::string triple;
    while (input >> triple) {
        if (triple.size() != 3)
            return 1;
        before.try_emplace(triple[0]);
        before[triple[1]].insert(triple[0]);
        before[triple[2]].insert(triple[1]);
    }
    if (before.empty())
        return 1;

    std::string order;
    while (!before.empty()) {
        std::string ready;
        for (const auto& [digit, parents] : before)
            if (parents.empty())
                ready += digit;
        if (ready.size() != 1)
            return 1; // The supplied data has a unique topological order.
        order += ready;
        before.erase(ready[0]);
        for (auto& entry : before)
            entry.second.erase(ready[0]);
    }
    std::cout << order << '\n';
}

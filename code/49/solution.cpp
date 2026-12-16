#include <algorithm>
#include <iostream>
#include <map>
#include <set>
#include <string>

int main() {
    constexpr int limit = 10'000;
    bool composite[limit]{};
    for (int p = 2; p * p < limit; ++p) {
        if (!composite[p]) {
            for (int m = p * p; m < limit; m += p)
                composite[m] = true;
        }
    }

    std::map<std::string, std::set<int>> groups;
    for (int c = 1001; c < limit; c += 2) {
        if (composite[c])
            continue;

        std::string digits = std::to_string(c);
        std::sort(digits.begin(), digits.end());
        auto& group = groups[digits];

        // Both endpoints are odd. The midpoint must be an earlier prime in this group.
        for (int a : group) {
            int b = (a + c) / 2;
            if (group.count(b) && !(a == 1487 && c == 8147)) {
                std::cout << a << b << c << '\n';
                return 0;
            }
        }
        group.insert(c);
    }
}

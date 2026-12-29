#include <algorithm>
#include <iostream>
#include <vector>

std::vector<int> group(int value, int limit) {
    std::vector<int> primes;
    int rest = value;
    for (int p = 2; p * p <= rest; ++p) {
        if (rest % p != 0)
            continue;
        rest /= p;
        if (rest % p == 0)
            return {};  // A radical cannot contain a squared prime.
        primes.push_back(p);
    }
    if (rest > 1)
        primes.push_back(rest);

    std::vector<int> members{value};
    for (int p : primes) {
        // Include entries appended during this pass to generate higher powers.
        int bound = limit / p;
        for (std::size_t i = 0; i < members.size(); ++i)
            if (members[i] <= bound)
                members.push_back(members[i] * p);
    }
    return members;
}

int main() {
    constexpr int limit = 100000, target = 10000;
    std::size_t rank = target;
    for (int value = 1; value <= target; ++value) {
        auto members = group(value, limit);
        if (rank <= members.size()) {
            std::sort(members.begin(), members.end());
            std::cout << members[rank - 1] << '\n';
            return 0;
        }
        rank -= members.size();
    }
}

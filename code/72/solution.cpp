#include <iostream>
#include <unordered_map>

std::unordered_map<int, long long> memo;

long long countFractions(int limit) {
    auto it = memo.find(limit);
    if (it != memo.end())
        return it->second;

    long long total = 1LL * limit * (limit - 1) / 2;
    // Subtract pairs with gcd >= 2, grouping equal quotients.
    for (int first = 2; first <= limit; ) {
        int quotient = limit / first;
        int last = limit / quotient;
        total -= (last - first + 1) * countFractions(quotient);
        first = last + 1;
    }
    return memo[limit] = total;
}

int main() {
    std::cout << countFractions(1000000) << '\n';
}

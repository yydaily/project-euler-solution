#include <iostream>
#include <unordered_map>

std::unordered_map<int, long long> memo;

// Sum floor(i / divisor) for i from 0 through n.
long long floorSum(int n, int divisor) {
    long long q = n / divisor;
    return divisor * q * (q - 1) / 2 + q * (n % divisor + 1);
}

long long countFractions(int limit) {
    auto it = memo.find(limit);
    if (it != memo.end())
        return it->second;

    long long total = floorSum(limit - 1, 2) - floorSum(limit, 3);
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
    std::cout << countFractions(12000) << '\n';
}

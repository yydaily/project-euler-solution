#include <iostream>
#include <unordered_set>
#include <vector>
using namespace std;

int main() {
    constexpr int limit = 100;
    vector<bool> grouped(limit + 1);
    int total = 0;

    for (int base = 2; base <= limit; ++base) {
        if (grouped[base])
            continue;
        if (base * base > limit) {
            total += limit - 1;
            continue;
        }

        // For a = base^k, only the exponent k*b matters within this group.
        unordered_set<int> exponents;
        int k = 1;
        for (int a = base; a <= limit; a *= base) {
            grouped[a] = true;
            for (int b = 2; b <= limit; ++b)
                exponents.insert(k * b);
            ++k;
        }
        total += exponents.size();
    }
    cout << total << '\n';
    return 0;
}

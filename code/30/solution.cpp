#include <array>
#include <iostream>
#include <unordered_map>
#include <vector>
using namespace std;

int main() {
    array<int, 10> fifthPowers{};
    for (int d = 0; d <= 9; ++d)
        fifthPowers[d] = d * d * d * d * d;

    // Split n into two blocks of at most three decimal digits.
    constexpr int base = 1000;
    array<int, base> powerSum{};
    for (int i = 1; i < base; ++i)
        powerSum[i] = powerSum[i / 10] + fifthPowers[i % 10];

    const int limit = 6 * fifthPowers[9];
    unordered_map<int, vector<int>> highParts;
    for (int a = 0; a <= limit / base; ++a)
        highParts[base * a - powerSum[a]].push_back(a);

    int total = 0;
    for (int b = 0; b < base; ++b) {
        auto it = highParts.find(powerSum[b] - b);
        if (it == highParts.end())
            continue;
        for (int a : it->second) {
            int n = base * a + b;
            if (n >= 10)
                total += n;
        }
    }
    cout << total << '\n';
    return 0;
}

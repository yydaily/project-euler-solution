#include <cstdint>
#include <iostream>
#include <vector>

int main() {
    constexpr int limit = 40'000'000, half = limit / 2;
    // Only the lower half can be used when computing another prime's weight.
    std::vector<std::uint16_t> weight(half / 2);
    std::vector<bool> composite(half / 2);
    for (int p = 3; p * p < limit; p += 2) {
        if (weight[p / 2] != 0) continue;
        int n = p * p;
        for (; n < half; n += 2 * p) weight[n / 2] = p;
        for (; n < limit; n += 2 * p) composite[(n - half) / 2] = true;
    }

    long long total = 0;
    for (int n = 3; n < limit; n += 2) {
        if (n < half) {
            int p = weight[n / 2];
            if (p != 0) {
                weight[n / 2] = weight[p / 2] + weight[n / p / 2];
                continue;
            }
        } else if (composite[(n - half) / 2]) {
            continue;
        }

        int odd = n - 1, a = 0;
        while (odd % 2 == 0) {
            odd /= 2;
            ++a;
        }
        int value = a + weight[odd / 2];
        if (n < half) weight[n / 2] = value;
        if (value + 2 == 25) total += n;
    }
    std::cout << total << '\n';
}

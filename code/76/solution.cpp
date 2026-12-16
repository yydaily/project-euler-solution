#include <array>
#include <iostream>

int main() {
    constexpr int target = 100;
    std::array<long long, target + 1> ways{};
    ways[0] = 1;
    // Exclude the single-part partition [target].
    for (int part = 1; part < target; ++part)
        for (int sum = part; sum <= target; ++sum)
            ways[sum] += ways[sum - part];
    std::cout << ways[target] << '\n';
}

#include <iostream>
#include <vector>

int main() {
    constexpr int bound = 1000000 / 4;
    std::vector<unsigned char> ways(bound + 1);
    for (int a = 1; a * (a + 1) <= bound; ++a) {
        // Each pair a < b gives one frame with 4*a*b tiles.
        for (int product = a * (a + 1); product <= bound; product += a) {
            if (ways[product] < 11) ++ways[product];
        }
    }
    int total = 0;
    for (int count : ways) {
        if (1 <= count && count <= 10) ++total;
    }
    std::cout << total << '\n';
}

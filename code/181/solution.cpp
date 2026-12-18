#include <iostream>

int main() {
    constexpr int black = 60, white = 40;
    long long ways[black + 1][white + 1] = {};
    ways[0][0] = 1;
    // Process each nonempty group type once, allowing unlimited copies.
    for (int i = 0; i <= black; ++i) {
        for (int j = 0; j <= white; ++j) {
            if (i == 0 && j == 0) continue;
            for (int b = i; b <= black; ++b) {
                for (int w = j; w <= white; ++w) {
                    ways[b][w] += ways[b - i][w - j];
                }
            }
        }
    }
    std::cout << ways[black][white] << '\n';
}

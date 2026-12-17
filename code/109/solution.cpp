#include <iostream>
#include <vector>

int main() {
    constexpr int limit = 100;
    // Zero represents an unused slot. Equal scores on different beds stay distinct.
    std::vector<int> scores{0, 25, 50};
    int finishes[limit]{};
    finishes[50] = 1;
    for (int i = 1; i <= 20; ++i) {
        for (int m = 1; m <= 3; ++m)
            scores.push_back(i * m);
        finishes[2 * i] = 1;
    }
    for (int i = 1; i < limit; ++i)
        finishes[i] += finishes[i - 1];

    int total = 0;
    for (std::size_t i = 0; i < scores.size(); ++i) {
        for (std::size_t j = i; j < scores.size(); ++j) {
            int remaining = limit - 1 - scores[i] - scores[j];
            if (remaining >= 0)
                total += finishes[remaining];
        }
    }
    std::cout << total << '\n';
}

#include <iostream>

int main() {
    constexpr int degree = 10;
    long long last[degree]{}, total = 0;
    for (int k = 1; k <= degree; ++k) {
        long long value = 1;
        for (int i = 0; i < degree; ++i)
            value = 1 - k * value;

        // The next prediction is the sum of the updated right edge.
        long long prediction = 0;
        for (int j = 0; j < k; ++j) {
            long long previous = last[j];
            last[j] = value;
            prediction += value;
            value -= previous;
        }
        total += prediction;
    }
    std::cout << total << '\n';
}

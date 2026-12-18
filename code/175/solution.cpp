#include <iostream>
#include <vector>

int main() {
    int p = 123456789, q = 987654321;
    std::vector<int> lengths;
    // Undo each maximal run of equal bits, from right to left.
    while (q > 0) {
        if (p > q) {
            int zeros = (p - 1) / q;
            lengths.push_back(zeros);
            p -= zeros * q;
        } else {
            lengths.push_back(q / p);
            q %= p;
        }
    }
    for (auto it = lengths.rbegin(); it != lengths.rend(); ++it) {
        if (it != lengths.rbegin()) std::cout << ',';
        std::cout << *it;
    }
    std::cout << '\n';
}

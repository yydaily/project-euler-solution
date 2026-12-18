#include <iostream>

long long visit(long long word, long long seen, int remaining) {
    // The last four bits must match the initial zero prefix.
    if (remaining == 0) return (word & 15) == 0 ? word >> 4 : 0;
    long long total = 0;
    for (int bit = 0; bit <= 1; ++bit) {
        long long child = (word << 1) | bit;
        long long flag = 1LL << (child & 31);
        if ((seen & flag) == 0) total += visit(child, seen | flag, remaining - 1);
    }
    return total;
}

int main() {
    std::cout << visit(0, 1, 31) << '\n';
}

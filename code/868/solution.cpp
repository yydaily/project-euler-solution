#include <iostream>
#include <algorithm>
#include <string>
long long solve(const std::string& target) {
    std::string order = target;
    std::sort(order.begin(), order.end());
    long long rank = 0;
    int size = 0;
    for (char c : order) {
        int pos = 0;
        for (char x : target) {
            if (x == c) break;
            if (x < c) ++pos;
        }
        ++size;
        rank = rank*size + (rank%2 ? pos : size-1-pos);
    }
    return rank;
}

int main() {
    std::cout << solve("NOWPICKBELFRYMATHS") << '\n';
}

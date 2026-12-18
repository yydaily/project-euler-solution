#include <iostream>
#include <limits>
#include <queue>

struct Node {
    long long value, p, d, e;
    bool operator<(const Node& other) const { return value > other.value; }
};

int main() {
    // d <= e, d*e = p*p+1. Both children have a larger product.
    std::priority_queue<Node> queue;
    queue.push({6, 1, 1, 2});
    long long last = 0;
    int remaining = 150000;
    while (!queue.empty()) {
        auto [value, p, d, e] = queue.top();
        queue.pop();
        if (value != last && --remaining == 0) {
            std::cout << value << '\n';
            return 0;
        }
        last = value;
        for (long long a : {d, e}) {
            long long q = p + a, other = d + e + 2 * p;
            // No descendant of an overflowing product can fit either.
            if (q > std::numeric_limits<long long>::max() / (q + a) / (q + other)) continue;
            queue.push({q * (q + a) * (q + other), q, a, other});
        }
    }
}

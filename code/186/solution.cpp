#include <array>
#include <iostream>
#include <vector>

constexpr int users = 1000000;

int nextNumber() {
    static std::array<int, 55> window{};
    static int index = 0;
    int i = index % 55;
    long long k = ++index;
    if (k <= 55) {
        window[i] = (100003 - 200003 * k + 300007 * k * k * k) % users;
    } else {
        // Slot i holds S(k-55), and i+31 holds S(k-24).
        window[i] = (window[i] + window[(i + 31) % 55]) % users;
    }
    return window[i];
}

int main() {
    // Each root stores the negative size of its component.
    std::vector<int> parent(users, -1);
    auto find = [&](int x) {
        while (parent[x] >= 0) {
            if (parent[parent[x]] >= 0) parent[x] = parent[parent[x]];
            x = parent[x];
        }
        return x;
    };

    int pm = 524287, calls = 0;
    while (-parent[pm] < 990000) {
        int a = nextNumber();
        int b = nextNumber();
        if (a == b) continue;
        ++calls;
        a = find(a);
        b = find(b);
        if (a == b) continue;
        if (parent[a] > parent[b]) std::swap(a, b);
        parent[a] += parent[b];
        parent[b] = a;
        if (pm == b) pm = a;
    }
    std::cout << calls << '\n';
}

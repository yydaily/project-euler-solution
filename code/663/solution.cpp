#include <iostream>
#include <vector>
#include <algorithm>

const int BLOCK = 64;
struct Node {
    long long sum = 0, prefix = -(1LL << 60), suffix = prefix, best = prefix;

    void merge(const Node& a, const Node& b) {
        sum = a.sum+b.sum;
        prefix = std::max(a.prefix, a.sum+b.prefix);
        suffix = std::max(b.suffix, b.sum+a.suffix);
        best = std::max(std::max(a.best, b.best), a.suffix+b.prefix);
    }

    void rebuild(const std::vector<long long>& data, int start, int n) {
        sum = prefix = suffix = best = data[start];
        for (int i = start+1; i < n && i < start+BLOCK; ++i) {
            long long x = data[i];
            sum += x;
            prefix = std::max(prefix, sum);
            suffix = std::max(x, suffix+x);
            best = std::max(best, suffix);
        }
    }
};

long long solve(int n, int skip, int end) {
    int base = 1;
    while (base*BLOCK < n) base *= 2;
    std::vector<long long> data(n);
    std::vector<Node> tree(2*base);

    int x = 0, y = 0, z = 1;
    long long total = 0;
    for (int i = 0; i < end; ++i) {
        if (i == skip) {
            for (int j = 0; j < n; j += BLOCK)
                tree[base+j/BLOCK].rebuild(data, j, n);
            for (int j = base-1; j > 0; --j) tree[j].merge(tree[2*j], tree[2*j+1]);
        }
        data[x] += 2*y-n+1;
        if (i >= skip) {
            int j = base+x/BLOCK;
            tree[j].rebuild(data, x/BLOCK*BLOCK, n);
            for (j /= 2; j > 0; j /= 2) tree[j].merge(tree[2*j], tree[2*j+1]);
            total += tree[1].best;
        }
        int next = (x+y+z)%n;
        x = z;
        z = (y+z+next)%n;
        y = next;
    }
    return total;
}

int main() {
    std::cout << solve(10000003, 10000000, 10200000) << '\n';
}

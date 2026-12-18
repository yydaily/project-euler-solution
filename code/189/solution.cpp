#include <iostream>
#include <numeric>
#include <vector>

int main() {
    std::vector<long long> ways{1};
    for (int row = 1; row <= 8; ++row) {
        // Prepend the new leftmost colour as the least significant ternary digit.
        int size = 3 * ways.size();
        std::vector<long long> next(size);
        for (int i = 0; i < size; ++i) next[i] = ways[i / 3];
        ways.swap(next);
        for (int stride = 3; stride < size; stride *= 3) {
            for (int start = 0; start < size; start += 3 * stride) {
                for (int offset = 0; offset < stride; ++offset) {
                    int pos = start + offset, left = offset / (stride / 3);
                    long long old[] = {ways[pos], ways[pos + stride], ways[pos + 2 * stride]};
                    long long total = old[0] + old[1] + old[2];
                    // Replace the upper neighbour by the new right neighbour.
                    for (int right = 0; right < 3; ++right) {
                        ways[pos + right * stride] = old[left] + (left == right ? total : old[right]);
                    }
                }
            }
        }
    }
    std::cout << std::accumulate(ways.begin(), ways.end(), 0LL) << '\n';
}

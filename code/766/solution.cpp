#include <iostream>
#include <vector>
#include <iomanip>
#include <unordered_set>

int solve() {
    // Each shape is a 2x2 row-major mask. Equal pieces form pairs.
    int shape[] = {7,7,14,14,5,5,15,3,1};
    int pos[] = {1,4,2,22,11,16,14,26};
    int masks[9][30] = {};
    long long start = 6 << 5;
    for (int i = 0; i <= 8; ++i) {
        if (i < 8) start |= (long long)pos[i] << (10+5*i);
        for (int p = 0; p < 30; ++p) {
            if ((shape[i]&10) != 0 && p%6 == 5) continue;
            if ((shape[i]&12) != 0 && p >= 24) continue;
            for (int j = 0; j < 4; ++j)
                if ((shape[i] >> j & 1) != 0)
                    masks[i][p] |= 1 << (p + j%2 + j/2*6);
        }
    }
    std::unordered_set<long long> seen{start};
    std::vector<long long> stack{start};

    int steps[] = {-6,6,-1,1};
    while (!stack.empty()) {
        long long key = stack.back(); stack.pop_back();
        long long anchors = key >> 10;
        int free = (1 << (key&31)) | (1 << ((key>>5)&31));
        int occupied = free;
        for (int i = 0; i < 8; ++i)
            occupied |= masks[i][(int)(anchors >> (5*i) & 31)];
        for (int i = 0; i < 10; ++i) {
            int row = i < 8 ? i : 8;
            int shift = i < 8 ? 10+5*i : 5*(i-8);
            int p = (int)(key >> shift & 31);
            int old = masks[row][p];
            for (int d : steps) {
                int q = p+d;
                if (q < 0 || q >= 30 || ((d == 1 || d == -1) && p/6 != q/6)) continue;
                int next = masks[row][q];
                if (next == 0) continue;
                long long moved = anchors;
                if (i >= 8) {
                    if ((next & occupied) != 0) continue;
                } else {
                    if ((next & ~(old | free)) != 0) continue;
                    moved += d * (1LL << (5*i));
                    int other = i^1;
                    int r = (int)(anchors >> (5*other) & 31);
                    if (shape[i] == shape[other] && (q < r) != (i < other))
                        moved += (r-q)*((1LL << (5*i)) - (1LL << (5*other)));
                }
                int empty = free ^ old ^ next;
                int lo = __builtin_ctz(empty);
                int hi = __builtin_ctz(empty & (empty-1));
                long long state = (moved << 10) | lo | (hi << 5);
                if (seen.insert(state).second) stack.push_back(state);
            }
        }
    }
    return  (int)seen.size();
}

int main() {
    std::cout << solve() << '\n';
}

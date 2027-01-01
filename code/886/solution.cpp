#include <iostream>
#include <numeric>
#include <vector>
constexpr int mod = 83456729;
constexpr int key[] = {1,3,5,7,11,13,15,17,21,33};

struct Groups {
    std::vector<int> count, stride, rank;
    std::vector<int> layer[18];

    Groups(std::vector<int> sizes) : count(sizes) {
        int states = 1;
        for (int c : count) {
            stride.push_back(states);
            states *= c+1;
        }
        rank.resize(states);
        for (int code = 0; code < states; ++code) {
            int used = 0;
            for (int g = 0; g < (int)count.size(); ++g)
                used += code / stride[g] % (count[g]+1);
            rank[code] = layer[used].size();
            layer[used].push_back(code);
        }
    }
};

int solve() {
    Groups even({5,4,2,2,1,1,1,1}), odd({4,3,2,1,1,1,1,1,1,1});
    bool ok[10][10];
    for (int g = 0; g < 10; ++g)
        for (int h = 0; h < 10; ++h) ok[g][h] = std::gcd(key[g],key[h]) == 1;
    std::vector<int> dp{1};
    int rows = 1, cols = 1, width = 1;
    for (int step = 0; step < 17; ++step) {
        const Groups& s = step % 2 == 0 ? even : odd;
        const auto& codes = s.layer[step/2+1];
        int groups = s.count.size();
        std::vector<int> next(codes.size()*rows*groups);
        for (int i = 0; i < (int)codes.size(); ++i) {
            int code = codes[i];
            for (int g = 0; g < groups; ++g) {
                int used = code / s.stride[g] % (s.count[g]+1);
                if (used == 0) continue;
                int prev = s.rank[code-s.stride[g]];
                for (int j = 0; j < rows; ++j) {
                    long long ways = 0;
                    for (int h = 0; h < width; ++h)
                        if (ok[g][h]) ways += dp[(j*cols+prev)*width+h];
                    next[(i*rows+j)*groups+g] = ways % mod;
                }
            }
        }
        cols = rows;
        rows = codes.size();
        width = groups;
        dp.swap(next);
    }
    // Both halves include the same central even group.
    long long total = 0;
    for (int i = 0; i < rows; ++i) {
        int code = even.layer[9][i];
        for (int g = 0; g < width; ++g) {
            if (code / even.stride[g] % (even.count[g]+1) == 0) continue;
            int other = even.rank[(int)even.rank.size()-1-code+even.stride[g]];
            for (int j = 0; j < cols; ++j) {
                long long x = dp[(i*cols+j)*width+g];
                long long y = dp[(other*cols+cols-1-j)*width+g];
                total += x*y%mod;
            }
        }
    }
    total %= mod;
    for (int c : even.count)
        for (int j = 2; j <= c; ++j) total = total*j%mod;
    for (int c : odd.count)
        for (int j = 2; j <= c; ++j) total = total*j%mod;
    return (int)total;
}

int main() {
    std::cout << solve() << '\n';
}

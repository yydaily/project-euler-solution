#include <iostream>
#include <vector>
#include <algorithm>
#include <unordered_map>
#include <string>

const long long MOD = 1000000007;
const int WIDTH = 9, HEIGHT = 10, DEGREE = WIDTH*HEIGHT+1;
std::vector<std::string> states;
std::unordered_map<std::string,int> ids;

// A partition is encoded by a string of component labels in first-seen order.
int number(std::string s) {
    int name[256] = {};
    int next = 'A';
    for (int i = 0; i < WIDTH; i++) {
        int x = (unsigned char)s[i];
        if (name[x] == 0) name[x] = next++;
        s[i] = (char)name[x];
    }
    auto key = s;
    if (ids.count(key) == 0) {
        ids[key] = states.size();
        states.push_back(key);
    }
    return ids[key];
}

long long inverse(long long a) {
    long long b = 1;
    for (long long e = MOD-2; e > 0; e >>= 1) {
        if ((e&1) != 0) b = b*a%MOD;
        a = a*a%MOD;
    }
    return b;
}

long long solve(long long n) {
    states.clear();
    ids.clear();
    number("ABCDEFGHI");
    std::vector<std::vector<int>> moves;
    for (int i = 0; i < (int)states.size(); ++i) {
        auto s = states[i];
        std::vector<int> row(2*WIDTH);
        for (int j = 0; j < WIDTH; ++j) {
            auto t = s;
            t[j] = 'Z';
            row[2*j] = number(t);
            if (j == 0) continue;
            t = s;
            for (int k = 0; k < WIDTH; k++)
                if (s[k] == s[j]) t[k] = s[j-1];
            row[2*j+1] = number(t);
        }
        moves.push_back(row);
    }

    int count = states.size(), stride = DEGREE+1;
    std::vector<long long> dp(count*stride);
    for (int q = 1; q <= DEGREE; ++q) dp[q] = 1;
    for (int r = 0; r < HEIGHT; r++) {
        for (int op = 0; op < 2*WIDTH; op++) {
            bool vertical = op%2 == 0;
            if ((vertical && r == 0) || op == 1) continue;
            // Every destination is a fixed point. Apply its own contribution first.
            for (int i = 0; i < count; ++i) {
                if (moves[i][op] != i) continue;
                for (int q = 1; q <= DEGREE; ++q) {
                    int pos = i*stride+q;
                    dp[pos] = vertical ? (q-1)*(dp[pos]%MOD) : 0;
                }
            }
            for (int i = 0; i < count; ++i) {
                int dest = moves[i][op];
                if (dest == i) continue;
                for (int q = 1; q <= DEGREE; ++q) {
                    int pos = i*stride+q;
                    long long v = dp[pos]%MOD;
                    dp[pos] = vertical ? -v : v;
                    dp[dest*stride+q] -= dp[pos];
                }
            }
        }
    }

    // Close every component on the last frontier.
    std::vector<long long> values(stride);
    for (int i = 0; i < count; ++i) {
        int blocks = 0;
        for (int j = 0; j < WIDTH; j++)
            blocks = std::max(blocks, states[i][j]-'A'+1);
        for (int q = 1; q <= DEGREE; ++q) {
            long long v = dp[i*stride+q];
            for (int j = 0; j < blocks; ++j) v = v*q%MOD;
            values[q] = (values[q]+v+MOD)%MOD;
        }
    }
    // Lagrange interpolation of the prefix sum, including S(0)=0.
    long long total = 0, prefix = 0;
    for (int i = 1; i <= DEGREE; ++i) {
        prefix = (prefix+values[i])%MOD;
        long long num = 1, den = 1;
        for (int j = 0; j <= DEGREE; ++j) {
            if (i == j) continue;
            num = num*((n-j)%MOD)%MOD;
            den = den*(i-j+MOD)%MOD;
        }
        total = (total+prefix*num%MOD*inverse(den))%MOD;
    }
    return total;
}

int main() {
    std::cout << solve(1112131415) << '\n';
}

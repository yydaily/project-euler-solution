#include <iostream>
#include <vector>
using Int = long long;
constexpr Int mod = 1000000007;

struct Block {
    Int len, count, sum, squares;
};

Block join(Block a, Block b) {
    Int x = a.len % mod;
    return {a.len+b.len, (a.count+b.count) % mod,
            (a.sum+b.sum+x*b.count) % mod,
            (a.squares+b.squares+2*x*b.sum+x*x % mod*b.count) % mod};
}

Int solve() {
    Int remaining = 10000000000000001LL;
    std::vector<Block> blocks = {{1,0,0,0},{2,1,1,1},{4,2,4,10}};
    while (blocks.back().len < remaining) {
        int k = blocks.size();
        blocks.push_back(join(join(blocks[k-1],blocks[k-2]),blocks[k-3]));
    }
    Block result{};
    for (int k = (int)blocks.size()-1; k >= 0; --k) {
        if (blocks[k].len > remaining) continue;
        result = join(result,blocks[k]);
        remaining -= blocks[k].len;
    }
    return result.squares;
}

int main() {
    std::cout << solve() << '\n';
}

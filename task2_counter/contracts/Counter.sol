// SPDX-License-Identifier: MIT
pragma solidity ^0.8.0;

/// @title Counter
/// @notice 一个简单的计数器合约，支持递增和查询当前值
contract Counter {
    uint256 private _count;

    event Incremented(address indexed caller, uint256 newCount);

    constructor(uint256 initialCount) {
        _count = initialCount;
    }

    /// @notice 将计数器加 1
    function increment() external {
        _count += 1;
        emit Incremented(msg.sender, _count);
    }

    /// @notice 返回当前计数值
    function getCount() external view returns (uint256) {
        return _count;
    }
}

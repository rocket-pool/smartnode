// SPDX-License-Identifier: GPL-3.0-only
pragma solidity 0.8.18;

// Contracts for testing evmgen. Run ./compile.sh after changing this file.

contract ExampleRegistry {
    mapping(bytes32 => address) private addresses;

    function setAddress(bytes32 _key, address _value) external {
        addresses[_key] = _value;
    }

    function getAddress(bytes32 _key) external view returns (address) {
        return addresses[_key];
    }
}

contract ExampleItem {
    uint256 private immutable id;

    constructor(uint256 _id) {
        id = _id;
    }

    function getID() external view returns (uint256) {
        return id;
    }

    function getShare(uint256 _amount) external view returns (uint256) {
        return _amount / id;
    }

    // Only some items have this
    function getSpecial() external view returns (uint256) {
        require(id % 2 == 0, "not special");
        return id;
    }
}

contract ExampleValues {
    enum Status { None, Active, Done }

    struct Point {
        uint32 x;
        uint64 y;
    }

    uint256 private number = 42;
    ExampleItem[] private items;

    function addItem() external {
        items.push(new ExampleItem(items.length + 1));
    }

    function setNumber(uint256 _value) external {
        number = _value;
    }

    // Results of every type
    function getNumber() external view returns (uint256) { return number; }
    function getAmount() external pure returns (uint256) { return 1.5 ether; }
    function getSigned() external pure returns (int256) { return -5; }
    function getFlag() external pure returns (bool) { return true; }
    function getText() external pure returns (string memory) { return "hello"; }
    function getData() external pure returns (bytes memory) { return hex"010203"; }
    function getNoData() external pure returns (bytes memory) { return ""; }
    function getHash() external pure returns (bytes32) { return bytes32(uint256(7)); }
    function getStatus() external pure returns (Status) { return Status.Done; }
    function getSmall() external pure returns (uint32) { return type(uint32).max; }
    function getPoint() external pure returns (Point memory) { return Point(1, 2); }
    function getSender() external view returns (address) { return address(this); }

    // Arguments of every type
    function echoText(string memory _value) external pure returns (string memory) { return _value; }
    function echoNumber(uint256 _value) external pure returns (uint256) { return _value; }
    function echoSigned(int256 _value) external pure returns (int256) { return _value; }
    function echoSmall(uint32 _value) external pure returns (uint32) { return _value; }
    function echoFlag(bool _value) external pure returns (bool) { return _value; }
    function echoHash(bytes32 _value) external pure returns (bytes32) { return _value; }
    function echoAddress(address _value) external pure returns (address) { return _value; }
    function add(uint256 _left, uint256 _right) external pure returns (uint256) { return _left + _right; }

    // Overloads
    function pick(uint256) external pure returns (uint256) { return 1; }
    function pick(address) external pure returns (uint256) { return 2; }

    // A parameter that is a Go keyword
    function getType(string memory _type) external pure returns (uint256) { return bytes(_type).length; }

    // A list
    function getItemCount() external view returns (uint256) { return items.length; }
    function getItemAt(uint256 _index) external view returns (address) { return address(items[_index]); }
}

// The part of Multicall2 that the bindings use
contract ExampleMulticall {
    struct Call {
        address target;
        bytes callData;
    }

    struct Result {
        bool success;
        bytes returnData;
    }

    function tryAggregate(bool requireSuccess, Call[] memory calls) external returns (Result[] memory returnData) {
        returnData = new Result[](calls.length);
        for (uint256 i = 0; i < calls.length; i++) {
            (bool success, bytes memory ret) = calls[i].target.call(calls[i].callData);
            if (requireSuccess) {
                require(success, "Multicall2 aggregate: call failed");
            }
            returnData[i] = Result(success, ret);
        }
    }
}
